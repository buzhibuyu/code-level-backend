package database

import "gorm.io/gorm"

type Databases struct {
	MySQL *gorm.DB
}
