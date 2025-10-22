package model

type User struct {
	ID           int64  `gorm:"primary_key";not_null;auto_increment" json:"id""`
	UserName     string `gorm:"not_null;unique_index" json:"user_name"`
	FirstName    string
	HashPassword string
}
