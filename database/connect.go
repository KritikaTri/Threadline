package database

import (
	"log"
	"os"

	"github.com/KritikaTri/streak/models"
	"github.com/KritikaTri/streak/msgqueue"
	"github.com/joho/godotenv"
	redis "github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB
var RedisClient *redis.Client

func Connect() {
	// godotenv.Load() only finds a local .env file; it's missing (and that's
	// fine) when env vars are already injected by the environment, e.g. via
	// docker-compose's env_file/environment.
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading configuration from the environment")
	}
	dsn := os.Getenv("DSN")

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Println("***********************FAIL******************* ")
		panic("Could not connect to the database")
	} else {
		log.Println("connect to postgres successfully")
	}

	log.Println("***********************CONNECTED TO POSTGRES DATABASE******************* ")
	DB = database
	database.AutoMigrate(
		&models.User{},
		&models.Chat{},
		&models.ContactList{},
		&models.ActivityEvent{},
	)

	msgqueue.ConnectoRabbitMQ()

	// redisAddress := os.Getenv("REDIS_ADDRESS")
	// rdb := redis.NewClient(&redis.Options{
	// 	Addr:     redisAddress,
	// 	Password: "", // no password set
	// 	DB:       0,  // use default DB
	// })

	// ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	// defer cancel()

	// _, err = rdb.Ping(ctx).Result()
	// if err != nil {
	// 	fmt.Println("Error connecting to Redis:", err)
	// 	return
	// }
	// log.Println("***********************CONNECTED TO REDIS********************* ")

	// RedisClient = rdb

}
