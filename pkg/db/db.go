package db

import (
	"fmt"
	"log"

	"prompttrack/internal/model"

	"github.com/spf13/viper"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

//初始化数据库连接函数，连接调用grom方法连接MySQL，

func InitDB() error {
	//DSN不能写死，应该从环境变量中读取，使用viper库读取环境变量
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		viper.GetString("DB_USER"),
		viper.GetString("DB_PASSWORD"),
		viper.GetString("DB_HOST"),
		viper.GetString("DB_PORT"),
		viper.GetString("DB_NAME"),
	)
	if dsn == "" {
		return fmt.Errorf("DB_DSN is empty")
	}

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}
	return nil
}

// 然后使用grom创建数据表，使用AutoMigrate方法自动迁移数据库结构
func MigrateDB() {
	err := DB.AutoMigrate(&model.Prompt{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
}

func InitConfig() {
	viper.SetConfigFile(".env")

	err := viper.ReadInConfig()
	if err != nil {
		log.Fatalf("Error reading config file: %v", err)
	}
}
