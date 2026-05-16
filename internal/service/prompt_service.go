package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"prompttrack/internal/model"
	"prompttrack/pkg/db"
	"prompttrack/pkg/redis"

	goredis "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var (
	ErrNotFound        = errors.New("prompt not found")
	ErrEmptyUpdate     = errors.New("no fields to update")
	ErrInvalidArgument = errors.New("invalid argument")
	ErrEmptyString     = errors.New("empty string is not allowed")
)

const (
	MinScore = 0
	MaxScore = 10
)

type UpdatePromptInput struct {
	Content   *string
	Title     *string
	ModelName *string
	Score     *float64
}

func validateScore(score float64) error {
	if score < MinScore || score > MaxScore {
		return fmt.Errorf("%w: score must be between %.1f and %.1f", ErrInvalidArgument, MinScore, MaxScore)
	}
	return nil
}

func SavePrompt(prompt *model.Prompt) error {
	if prompt == nil {
		return ErrInvalidArgument
	}

	prompt.Content = strings.TrimSpace(prompt.Content)
	prompt.Title = strings.TrimSpace(prompt.Title)
	prompt.ModelName = strings.TrimSpace(prompt.ModelName)

	if prompt.Content == "" {
		return fmt.Errorf("%w: content", ErrEmptyString)
	}
	if prompt.Title == "" {
		return fmt.Errorf("%w: title", ErrEmptyString)
	}
	if prompt.ModelName == "" {
		return fmt.Errorf("%w: model_name", ErrEmptyString)
	}
	if err := validateScore(prompt.Score); err != nil {
		return err
	}

	return db.DB.Create(prompt).Error
}

func DeletePrompt(id uint) error {
	if id == 0 {
		return ErrInvalidArgument
	}

	result := db.DB.Delete(&model.Prompt{}, id)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func GetPromptByID(id uint) (*model.Prompt, error) {
	if id == 0 {
		return nil, ErrInvalidArgument
	}

	ctx := context.Background()

	var prompt model.Prompt
	// 先从 redis 缓存中获取，如果没有再从数据库中获取，并将结果写入缓存。
	key := fmt.Sprintf("prompt:%d", id)
	val, err := redis.RedisClient.Get(ctx, key).Result()
	if err == nil {
		//防止设置的空值被反序列化成一个无效的 Prompt 对象，导致缓存穿透
		if val == "" {
			return nil, ErrNotFound
		}
		cached, derr := deserializePrompt(val)
		if derr == nil {
			return cached, nil
		}
		// 缓存内容损坏/格式不对：删掉缓存后回源数据库
		_ = redis.RedisClient.Del(ctx, key).Err()
	} else if !errors.Is(err, goredis.Nil) {
		// Redis 异常时降级到数据库（缓存为可选依赖）
		// 这里不直接返回 err，避免因缓存故障影响核心读能力。
		log.Printf("Redis 异常，已降级查库: %v", err)
	}

	// 缓存未命中或不可用：从数据库中获取
	dbErr := db.DB.First(&prompt, id).Error
	if dbErr != nil {
		if errors.Is(dbErr, gorm.ErrRecordNotFound) {
			//防止缓存穿透，缓存一个空结果，设置过期时间为 30 秒（best-effort）
			_ = redis.RedisClient.Set(ctx, key, "", 30*time.Second).Err()
			return nil, ErrNotFound
		}
		return nil, dbErr
	}

	// 将结果写入缓存，设置过期时间为 5 分钟（best-effort）
	if s, serr := serializePrompt(&prompt); serr == nil {
		_ = redis.RedisClient.Set(ctx, key, s, 5*time.Minute).Err()
	}

	return &prompt, nil
}

func GetPrompts(page, pageSize int) ([]model.Prompt, int64, error) {
	if page <= 0 || pageSize <= 0 {
		return nil, 0, ErrInvalidArgument
	}

	var prompts []model.Prompt
	var total int64

	if err := db.DB.Model(&model.Prompt{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := db.DB.
		Order("id DESC").
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		Find(&prompts).Error

	return prompts, total, err
}

func UpdatePrompt(id uint, in UpdatePromptInput) error {
	if id == 0 {
		return ErrInvalidArgument
	}

	update := map[string]interface{}{}

	if in.Content != nil {
		v := strings.TrimSpace(*in.Content)
		if v == "" {
			return fmt.Errorf("%w: content", ErrEmptyString)
		}
		update["content"] = v
	}

	if in.Title != nil {
		v := strings.TrimSpace(*in.Title)
		if v == "" {
			return fmt.Errorf("%w: title", ErrEmptyString)
		}
		update["title"] = v
	}

	if in.ModelName != nil {
		v := strings.TrimSpace(*in.ModelName)
		if v == "" {
			return fmt.Errorf("%w: model_name", ErrEmptyString)
		}
		update["model_name"] = v
	}

	if in.Score != nil {
		if err := validateScore(*in.Score); err != nil {
			return err
		}
		update["score"] = *in.Score
	}

	if len(update) == 0 {
		return ErrEmptyUpdate
	}

	result := db.DB.Model(&model.Prompt{}).
		Where("id = ?", id).
		Updates(update)

	if result.Error != nil {
		return fmt.Errorf("update prompt id=%d: %w", id, result.Error)
	}

	if result.RowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

// redis序列化和反序列化函数
func serializePrompt(prompt *model.Prompt) (string, error) {
	if prompt == nil {
		return "", ErrInvalidArgument
	}
	b, err := json.Marshal(prompt)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func deserializePrompt(s string) (*model.Prompt, error) {
	if strings.TrimSpace(s) == "" {
		return nil, ErrInvalidArgument
	}

	var p model.Prompt
	if err := json.Unmarshal([]byte(s), &p); err != nil {
		return nil, err
	}
	return &p, nil
}
