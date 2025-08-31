package ProductService

import (
	"fmt"
	"github.com/jst-Frenzy/orderService/internal/kafka"
	"gorm.io/gorm"
)

type PostgresRepository interface {
	GetAllProducts() ([]Product, error)
	GetProductsByQuery(query string) ([]Product, error)
	AddProduct(product *Product) error
	AddGroupCache(groupData kafka.GroupCache) error
	AddProductToGroup(data ProductToGroup) error
	UpdateProductStatusInGroup(groupID, productID int, isPurchased bool) error
	DeleteProductFromGroup(productID, groupID int) error
}

type postgresRepository struct {
	db *gorm.DB
}

func NewPostgresRepository(db *gorm.DB) *postgresRepository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) GetAllProducts() ([]Product, error) {
	var products []Product
	if err := r.db.Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

func (r *postgresRepository) GetProductsByQuery(query string) ([]Product, error) {
	var products []Product
	fmt.Println(query)
	if err := r.db.Where("name ILIKE ?", "%"+query+"%").Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

func (r *postgresRepository) AddProduct(product *Product) error {
	if err := r.db.Create(&product).Error; err != nil {
		return err
	}
	return nil
}

func (r *postgresRepository) AddGroupCache(groupData kafka.GroupCache) error {
	if err := r.db.Table("group_cache").Create(&groupData).Error; err != nil {
		return err
	}
	return nil
}

func (r *postgresRepository) AddProductToGroup(data ProductToGroup) error {
	if err := r.db.Table("group_products").Create(&data).Error; err != nil {
		return err
	}
	return nil
}

func (r *postgresRepository) UpdateProductStatusInGroup(groupID, productID int, isPurchased bool) error {
	if err := r.db.Table("group_products").Where("group_id = ? AND product_id = ?", groupID, productID).Update("is_purchased", isPurchased).Error; err != nil {
		return err
	}
	return nil
}

func (r *postgresRepository) DeleteProductFromGroup(productID, groupID int) error {
	if err := r.db.Table("group_products").Where("group_id = ? AND product_id = ?", groupID, productID).Delete(&ProductToGroup{}).Error; err != nil {
		return err
	}
	return nil
}

