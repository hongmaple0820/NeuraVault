var db *gorm.DB

// InitDB 初始化全局数据库实例
func InitDB(database *gorm.DB) {
	db = database
}

// GetDB 获取数据库实例
func GetDB() *gorm.DB {
	return db
}
