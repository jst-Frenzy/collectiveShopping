package notificationService

import (
	"errors"
	"github.com/jst-Frenzy/colectiveShopping/notificationService/internal/kafka"
	"github.com/jst-Frenzy/colectiveShopping/notificationService/internal/mailing"
)

type Service struct {
	repo   Repository
	sender mailing.Sender
}

func NewService(repo Repository, sender mailing.Sender) *Service {
	return &Service{
		repo:   repo,
		sender: sender,
	}
}

func (s *Service) HandleGroupMessage(msg kafka.GroupNotify) error {
	ev := msg.Event
	var emails []string
	var body, subject string
	switch ev {
	case "add":
		groupName, emailList, err := s.repo.GetGroupData(msg.GroupID, msg.UserID)
		if err != nil {
			return err
		}
		userName, err := s.repo.GetUserName(msg.UserID)
		if err != nil {
			return err
		}
		subject = "Новый участник"
		body = "В группе " + groupName + "новый участник: " + userName
		emails = emailList
	case "change":
		groupName, userEmail, err := s.repo.GetGroupName(msg.GroupID, msg.UserID)
		if err != nil {
			return err
		}
		subject = "Роль изменена"
		body = "Ваша роль в группе " + groupName + " изменена на: " + msg.Role
		emails = []string{userEmail}
	case "delete":
		groupName, userEmail, err := s.repo.GetGroupName(msg.GroupID, msg.UserID)
		if err != nil {
			return err
		}
		subject = "Удаление из группы"
		body = "Вас удалили из группы " + groupName
		emails = []string{userEmail}
	default:
		return errors.New("unknown event type")
	}

	if err := s.sender.SendMail(emails, subject, body); err != nil {
		return err
	}

	return nil
}

func (s *Service) HandleProductMessage(msg kafka.ProductNotify) error {
	ev := msg.Event

	groupName, emailList, err := s.repo.GetGroupData(msg.GroupID, msg.UserID)
	if err != nil {
		return err
	}

	productName, err := s.repo.GetProductName(msg.ProductID)
	if err != nil {
		return err
	}

	var subject, body string

	switch ev {
	case "add":
		subject = "Новый продукт!"
		body = "В группе " + groupName + " новый продукт: " + productName
	case "update":
		var status string
		if msg.IsPurchased {
			status = "приобретено"
		} else {
			status = "не приобретено"
		}

		subject = "Обновление статуса продукта!"
		body = "Статус продукта " + productName + " в группе " + groupName + " изменен: " + status
	case "delete":
		subject = "Удален продукт"
		body = "В группе " + groupName + " удален продукт: " + productName
	default:
		return errors.New("unknown event type")
	}

	if err = s.sender.SendMail(emailList, subject, body); err != nil {
		return err
	}

	return nil
}
