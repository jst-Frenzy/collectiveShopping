package ProductService

import (
	"github.com/jst-Frenzy/orderService/internal/kafka"
	"log"
)

const kafkaTopicNameForNotify = "notify"

type ProductService struct {
	repoPostgres PostgresRepository
	repoRedis    RedisRepository
	producer     kafka.Producer
}

func NewProductService(repoPostgres PostgresRepository, reposRedis RedisRepository, prod kafka.Producer) *ProductService {
	return &ProductService{
		repoPostgres: repoPostgres,
		repoRedis:    reposRedis,
		producer:     prod,
	}
}

func (s *ProductService) GetAllProducts() ([]Product, error) {
	return s.repoPostgres.GetAllProducts()
}

func (s *ProductService) GetProductsByQuery(query string) ([]Product, error) {
	return s.repoPostgres.GetProductsByQuery(query)
}

func (s *ProductService) AddProduct(product *Product) error {
	if err := s.repoPostgres.AddProduct(product); err != nil {
		return err
	}
	if err := s.repoRedis.AddProductToRedis(product); err != nil {
		log.Printf("error to add to redis: %v", err)
	}
	return nil
}

func (s *ProductService) AddProductToGroup(data ProductToGroup, adderID int) error {
	if err := s.repoPostgres.AddProductToGroup(data); err != nil {
		return err
	}

	productNotify := kafka.ProductNotify{
		Event:     "add",
		ProductID: data.ProductID,
		GroupID:   data.GroupID,
		UserID:    adderID,
	}

	if err := s.producer.SendProductNotify(productNotify, kafkaTopicNameForNotify); err != nil {
		log.Printf("error to send message")
	}

	return nil
}

func (s *ProductService) UpdateProductStatus(data ProductToGroup, updaterId int) error {
	if err := s.repoPostgres.UpdateProductStatusInGroup(data.GroupID, data.ProductID, data.IsPurchased); err != nil {
		return err
	}

	productNotify := kafka.ProductNotify{
		Event:       "update",
		ProductID:   data.ProductID,
		GroupID:     data.GroupID,
		IsPurchased: data.IsPurchased,
		UserID:      updaterId,
	}

	if err := s.producer.SendProductNotify(productNotify, kafkaTopicNameForNotify); err != nil {
		log.Printf("error to send message")
	}

	return nil
}

func (s *ProductService) DeleteProductFromGroup(productID, groupID, deleterID int) error {
	if err := s.repoPostgres.DeleteProductFromGroup(productID, groupID); err != nil {
		return err
	}

	productNotify := kafka.ProductNotify{
		Event:     "delete",
		ProductID: productID,
		GroupID:   groupID,
		UserID:    deleterID,
	}

	if err := s.producer.SendProductNotify(productNotify, kafkaTopicNameForNotify); err != nil {
		return err
	}

	return nil
}

func (s *ProductService) HandleMessage(groupData kafka.GroupCache) error {
	return s.repoPostgres.AddGroupCache(groupData)
}
