package servers

import (
	"fmt"
	"time"

	// "github.com/Nerzal/gocloak/v13"
	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"user-service/configs"
	"user-service/logs"
	"user-service/pkg/utils"
)

type server struct {
	App   *fiber.App
	Db    *gorm.DB
	Db2   *gorm.DB
	Cfg   *configs.Config
	Redis *redis.Client
	// Keycloak      *gocloak.GoCloak
	Cron          *cron.Cron
	RabbitConn    *amqp.Connection
	RabbitChannel *amqp.Channel
	Shd           *SharedDeps
}

func NewServer(
	cfg *configs.Config,
	db *gorm.DB,
	db2 *gorm.DB,
	redis *redis.Client,
	// keycloak *gocloak.GoCloak,
	RabbitConn *amqp.Connection,
	RabbitChannel *amqp.Channel,

) *server {

	s := &server{
		App: fiber.New( /*fiber.Config{
			Prefork: cfg.App.Mode == "release", // production Prefork : true
			// Prefork: false,
		}*/),
		Db:    db,
		Db2:   db2,
		Cfg:   cfg,
		Redis: redis,
		// Keycloak:      keycloak,
		Cron:          cron.New(),
		RabbitConn:    RabbitConn,
		RabbitChannel: RabbitChannel,
	}
	s.Shd = initSharedDeps(s)
	return s
}

func (s *server) Start() {

	defer func() {
		logs.Info("♻️ Graceful Shutdown: Closing resources...")
		if s.RabbitChannel != nil {
			if err := s.RabbitChannel.Close(); err != nil {
				logs.Error("Failed to close RabbitMQ channel", zap.Error(err))
			}
		}
		if s.RabbitConn != nil {
			if err := s.RabbitConn.Close(); err != nil {
				logs.Error("Failed to close RabbitMQ connection", zap.Error(err))
			}
		}
		if s.Cron != nil {
			s.Cron.Stop()
		}
	}()

	if err := s.Handlers(); err != nil {
		logs.Fatal("Failed to setup handlers", zap.Error(err))
	}

	s.StartCronJob()
	s.startRabbitMQ()

	go func() {

		s.Shd.MasterService.SyncAllData()

		if err := s.Shd.UserService.SyncAllUsersData(); err != nil {
			logs.Error("User Data Sync failed", zap.Error(err))
		}
	}()

	fiberConnURL, err := utils.UrlBuilder("fiber", s.Cfg)
	if err != nil {
		logs.Fatal("Failed to build fiber URL", zap.Error(err))
	}

	logs.Info("Starting Fiber server",
		zap.String("mode", s.Cfg.App.Mode),
		zap.String("port", s.Cfg.App.Port),
		zap.String("url", fiberConnURL),
	)

	if err := s.App.Listen(fiberConnURL); err != nil {
		logs.Fatal("Fiber server failed to listen", zap.Error(err))
	}

}

func (s *server) startRabbitMQ() {
	// สร้าง Goroutine แยกออกมาเพื่อไม่ให้ขวาง Start() หลัก
	go func() {
		for {
			logs.Info("🐰 RabbitMQ: Attempting to setup consumer...")

			// 1. ตั้งค่า QoS
			if err := s.RabbitChannel.Qos(10, 0, false); err != nil {
				logs.Fatal("Failed to set QoS", zap.Error(err))
			}

			// 2. Declare Queue และ Bind (โค้ดเดิมของคุณ)
			q, _ := s.RabbitChannel.QueueDeclare("user_service_trigger_queue", true, false, false, false, nil)
			keys := []string{
				"autocorp.company.begin",
				"autocorp.department.begin",
				"autocorp.section.begin",
				"autocorp.position.begin",
				"autocorp.user.begin",
			}
			for _, key := range keys {
				if err := s.RabbitChannel.QueueBind(q.Name, key, "authen_event_topic", false, nil); err != nil {
					logs.Fatal(fmt.Sprintf("Failed to bind queue %s to key %s", q.Name, key), zap.Error(err))
				}
			}

			// 3. เริ่มฟังข้อความ
			msgs, err := s.RabbitChannel.Consume(q.Name, "", false, false, false, false, nil)
			if err != nil {
				logs.Error("Failed to start consuming", zap.Error(err))
				time.Sleep(5 * time.Second) // รอ 5 วิแล้วลองใหม่
				continue
			}

			// --- ส่วนสำคัญ: ดักจับตอนหลุด ---
			notifyClose := s.RabbitChannel.NotifyClose(make(chan *amqp.Error))

			// 4. รัน Consumer loop
			go func() {
				for d := range msgs {
					s.Shd.ConsumerController.HandleMessage(d)
				}
			}()

			// บรรทัดนี้จะ "Block" รอจนกว่า Channel จะหลุด
			errClose := <-notifyClose
			logs.Warn("❌ RabbitMQ Channel closed. Retrying connection...", zap.Error(errClose))

			// ก่อนจะวนลูปใหม่ เราต้องสร้าง Channel ใหม่จาก Connection เดิม (หรือ Re-dial Connection ใหม่)
			// หมายเหตุ: ในขั้นสูงกว่านี้ อาจต้องเช็ค s.RabbitConn.IsClosed() ด้วย
			s.reconnectChannel()
		}
	}()
}

// ฟังก์ชันช่วยสำหรับสร้าง Channel ใหม่เมื่ออันเดิมตาย
// func (s *server) reconnectChannel() {
// 	for {
// 		ch, err := s.RabbitConn.Channel()
// 		if err == nil {
// 			s.RabbitChannel = ch
// 			return
// 		}
// 		logs.Error("Failed to reopen channel, retrying...", zap.Error(err))
// 		time.Sleep(5 * time.Second)
// 	}
// }
func (s *server) reconnectChannel() {
    for {
        // 1. ถ้า Connection เดิมตาย หรือ nil ให้ต่อใหม่ทั้งก้อน
        if s.RabbitConn == nil || s.RabbitConn.IsClosed() {
            logs.Info("🔄 RabbitMQ: Connection is closed, redialing...")
            
            // ใส่ Logic การต่อ Connection ใหม่ตรงนี้ (เช่น amqp.Dial)
            // หรือเรียกฟังก์ชันที่ใช้สร้าง Connection ตอนแรก
			uri,err := utils.UrlBuilder("rabbitmq",s.Cfg)
			if  err != nil {
				logs.Fatal(err)
			}
            newConn, err := amqp.Dial(uri) // ตัวอย่าง URL
            if err != nil {
                logs.Error("❌ Failed to reconnect Connection, retrying in 5s...", zap.Error(err))
                time.Sleep(5 * time.Second)
                continue
            }
            s.RabbitConn = newConn
        }

        // 2. เมื่อ Connection พร้อมแล้ว ค่อยขอ Channel
        ch, err := s.RabbitConn.Channel()
        if err == nil {
            s.RabbitChannel = ch
            logs.Info("✅ RabbitMQ: Channel reopened successfully")
            return
        }

        logs.Error("❌ Failed to reopen channel, retrying in 5s...", zap.Error(err))
        time.Sleep(5 * time.Second)
    }
}

// func (s *server) startRabbitMQ() {
// 	if err := s.RabbitChannel.Qos(10, 0, false); err != nil {
// 		logs.Error("Failed to set QoS", zap.Error(err))
// 	}

// 	q, err := s.RabbitChannel.QueueDeclare(
// 		"user_service_trigger_queue", // ชื่อคิว
// 		true, false, false, false, nil,
// 	)
// 	if err != nil {
// 		logs.Fatal("Failed to declare queue", zap.Error(err))
// 	}

// 	keys := []string{
// 		"autocorp.company.begin",
// 		"autocorp.department.begin",
// 		"autocorp.section.begin",
// 		"autocorp.position.begin",
// 	}

// 	for _, key := range keys {
// 		s.RabbitChannel.QueueBind(q.Name, key, "authen_event_topic", false, nil)
// 	}

// 	// 3. เริ่มฟังข้อความ
// 	msgs, err := s.RabbitChannel.Consume(
// 		q.Name,
// 		"",    // consumer tag
// 		false, // auto-ack เป็น false เพราะเราทำ Ack เองใน Controller
// 		false,
// 		false,
// 		false,
// 		nil,
// 	)
// 	if err != nil {
// 		logs.Fatal("Failed to start consuming", zap.Error(err))
// 	}

// 	// 4. รันลูปรับข้อความแบบ Background
// 	go func() {
// 		logs.Info("🐰 RabbitMQ Consumer is waiting for 'begin' signals...")
// 		for d := range msgs {
// 			// เรียก HandleMessage จาก Controller ที่อยู่ใน SharedDeps
// 			s.Shd.ConsumerController.HandleMessage(d)
// 		}
// 	}()
// }
