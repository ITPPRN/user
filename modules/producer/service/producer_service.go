package service

import (
	"user-service/modules/entities/events"
	"user-service/modules/entities/models"
)

type producerService struct {
	eventProducer models.EvenProducer
}

func NewProducerService(eventProducer models.EvenProducer) models.ProducerService {
	return &producerService{eventProducer}
}

func (obj *producerService) UserChange(event *events.MessageUserEvent) error {
	return obj.eventProducer.Producer(event)
}

func (obj *producerService) CompanyChange(event *events.MessageCompaniesEvent) error {
	return obj.eventProducer.Producer(event)
}

func (obj *producerService) DepartmentChange(event *events.MessageDepartmentEvent) error {
	return obj.eventProducer.Producer(event)
}

func (obj *producerService) SectionChange(event *events.MessageSectionEvent) error {
	return obj.eventProducer.Producer(event)
}

func (obj *producerService) PositionChange(event *events.MessagePositionEvent) error {
	return obj.eventProducer.Producer(event)
}


