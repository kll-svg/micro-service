package main

import (
	"fmt"
	"go-micro.dev/v4"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"user/domain/repository"
	service2 "user/domain/service"
	"user/handler"
	user "user/proto"
)

func main() {
	// Create service
	srv := micro.NewService(
		micro.Name("user"),
		micro.Version("latest"),
	)
	srv.Init()
	dsn := "root:ZhengZhiXing719@tcp(127.0.0.1:3306)/user?charset=%s&parseTime=True&loc=Local"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		fmt.Println(err)
	}
	defer sqlDB.Close()
	//db.SingularTable(true)
	//rp := repository.NewUserRepository(db)
	//rp.InitTable()
	userDataService := service2.NewUserDataService(repository.NewUserRepository(db))

	err = user.RegisterUserHandler(srv.Server(), &handler.User{UserDataService: userDataService})
	if err != nil {
		fmt.Println(err)
	}
	//// Register handler
	//pb.RegisterUserServer(srv.Server(), handler.New())

	// Run service
	if err := srv.Run(); err != nil {
		fmt.Println(err)
	}
}
