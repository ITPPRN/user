package controller

import (
	"fmt"
	"strings"

	amqp "github.com/rabbitmq/amqp091-go"

	"user-service/logs"
	"user-service/modules/entities/models"
)

type MessageProcessor func(body []byte) error

type consumerController struct {
	userService   models.UsersService
	masterService models.MasterService
	processors    map[string]MessageProcessor
}

func NewConsumerController(userService models.UsersService, mu models.MasterService) models.ConsumerController {
	h := &consumerController{
		userService:   userService,
		masterService: mu,
	}

	// ลงทะเบียน Handlers ไว้ที่นี่ที่เดียว
	h.processors = map[string]MessageProcessor{
		"autocorp.company.begin":    h.processAllCompany,
		"autocorp.department.begin": h.processAllDepartment,
		"autocorp.section.begin":    h.processAllSection,
		"autocorp.position.begin":   h.processAllPosition,
		"autocorp.user.begin":       h.processAllUsers,
	}

	return h
}

func (h *consumerController) HandleMessage(d amqp.Delivery) {

	processor, ok := h.processors[d.RoutingKey]
	if !ok {
		logs.Warn(fmt.Sprintf("No processor found for key: %s", d.RoutingKey))
		if err := d.Ack(false); err != nil {
			logs.Error(fmt.Sprintf("Failed to acknowledge message: %s", err.Error()))
		}
		return
	}

	if err := processor(d.Body); err != nil {
		if isFatalError(err) {
			logs.Warn(fmt.Sprintf("Fatal error (Discarding): %v", err))
			if err := d.Ack(false); err != nil {
				logs.Error(fmt.Sprintf("Failed to acknowledge message: %s", err.Error()))
			}
		} else {
			logs.Warn(fmt.Sprintf("Transient error (Retrying): %v", err))
			if errNack := d.Nack(false, true); errNack != nil {
				logs.Error(fmt.Sprintf("Failed to Nack message: %v", errNack))
			}
		}
		return
	}
	if err := d.Ack(false); err != nil {
		logs.Error(fmt.Sprintf("Failed to acknowledge message: %s", err.Error()))
	}
}

func isFatalError(err error) bool {
	if strings.Contains(err.Error(), "unmarshal") || strings.Contains(err.Error(), "invalid character") {
		return true
	}
	return false
}

func (h *consumerController) processAllCompany(body []byte) error {
	logs.Info("📥 Received Request: Broadcasting companies local data to other services...")
	return h.masterService.BroadcastAllLocalCompanies()
}

func (h *consumerController) processAllDepartment(body []byte) error {
	logs.Info("📥 Received Request: Broadcasting department local data to other services...")
	return h.masterService.BroadcastAllLocalDepartments()
}

func (h *consumerController) processAllSection(body []byte) error {
	logs.Info("📥 Received Request: Broadcasting section local data to other services...")
	return h.masterService.BroadcastAllLocalSections()
}

func (h *consumerController) processAllPosition(body []byte) error {
	logs.Info("📥 Received Request: Broadcasting position local data to other services...")
	return h.masterService.BroadcastAllLocalPositions()
}

func (h *consumerController) processAllUsers(body []byte) error {
	logs.Info("📥 Received Request: Broadcasting position local data to other services...")
	return h.userService.BroadcastAllLocalUsers()
}

