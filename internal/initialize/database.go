package initialize

import (
	"fmt"
	"time"

	"github.com/congtuan0104/go-ecommerce-backend-api/global"
	"github.com/congtuan0104/go-ecommerce-backend-api/internal/modules/user/model"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gen"
	"gorm.io/gorm"
)

func InitDatabase() {
	// lấy thông tin config postgres từ env
	dbConfig := global.Config.Database

	// chuyển config thành connection string
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable TimeZone=Asia/Shanghai", dbConfig.Host, dbConfig.Port, dbConfig.Username, dbConfig.Password, dbConfig.DbName)

	// khởi tạo kết nối đến postgres
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		SkipDefaultTransaction: false,
	})

	// nếu kết nối lỗi thì dừng
	if err != nil {
		panic(err)
	}

	// thông báo kết quả kết nối thành công
	fmt.Println("Postgres connect success")

	// Gắn instance của postgres vào global
	global.Database = db

	SetPool()
	// migrateTables()
}

func SetPool() {
	sqlDb, err := global.Database.DB()
	if err != nil {
		global.Logger.Error("set sql db pool error")
	}

	sqlDb.SetMaxIdleConns(global.Config.Database.MaxIdleConns)
	sqlDb.SetMaxOpenConns(global.Config.Database.MaxOpenConns)
	sqlDb.SetConnMaxLifetime(time.Duration(global.Config.Database.ConnMaxLifetime))
}

func migrateTables() {
	err := global.Database.AutoMigrate(
		&model.User{},
		&model.Role{},
	)

	if err != nil {
		global.Logger.Error("migrate tables error", zap.Error(err))
	}
}

func generateTableDAO() {
	g := gen.NewGenerator(gen.Config{
		OutPath: "./internal/models",
		Mode:    gen.WithoutContext | gen.WithDefaultQuery | gen.WithQueryInterface | gen.WithGeneric, // generate mode
	})

	g.UseDB(global.Database) // reuse your gorm db
	g.GenerateAllTable()

	// Generate basic type-safe DAO API for struct `model.User` following conventions
	// g.ApplyBasic(model.User{})
	// g.ApplyBasic(model.Role{})

	// // Generate Type Safe API with Dynamic SQL defined on Querier interface for `model.User` and `model.Company`
	// g.ApplyInterface(func(Querier){}, model.User{}, model.Company{})

	// // Generate the code
	// g.Execute()

}
