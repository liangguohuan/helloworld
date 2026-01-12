package examples

import (
	"context"
	"fmt"
	"time"

	"helloworld/internal/data/sqllogger"
	"helloworld/internal/server"

	"github.com/go-kratos/kratos/v2/log"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// Example 1: 初始化追踪器
func InitializeTracingExample() error {
	// 配置 Jaeger endpoint (通常从配置文件读取)
	jaegerEndpoint := "localhost:4318"
	serviceName := "helloworld"
	serviceVersion := "v1.0.0"

	// 初始化全局 TracerProvider
	// 这会为所有组件提供追踪能力
	if err := server.SetTracerProvider(jaegerEndpoint, serviceName, serviceVersion); err != nil {
		return fmt.Errorf("failed to initialize tracer: %w", err)
	}

	log.Info("Tracing initialized successfully")
	return nil
}

// Example 2: SQL 追踪使用示例
func SQLTracingExample() {
	// 创建 SQL logger (会自动追踪所有 SQL 操作)
	sqlWriter := sqllogger.NewWriter("logs/sql")

	// 写入 SQL 查询 - 自动创建追踪
	query := "SELECT * FROM users WHERE status = 'active'"
	_, err := sqlWriter.Write([]byte(query))
	if err != nil {
		log.Errorf("Failed to write SQL log: %v", err)
	}

	// 在 Jaeger UI 中可以看到:
	// Service: helloworld-sql
	// Operation: sql.log
	// Attributes: sql.preview, sql.length, log.file, etc.
}

// Example 3: 带上下文的 SQL 追踪
func SQLTracingWithContextExample(ctx context.Context) {
	sqlWriter := sqllogger.NewWriter("logs/sql")

	// 使用带上下文的方法，可以与其他追踪关联
	query := "UPDATE orders SET status = 'completed' WHERE id = 123"
	_, err := sqlWriter.WriteWithContext(ctx, []byte(query))
	if err != nil {
		log.Errorf("Failed to write SQL log: %v", err)
	}

	// 这个 SQL 追踪会作为父 span 的子 span 出现在 Jaeger 中
}

// Example 4: Cron 任务追踪示例
func CronTracingExample() {
	logger := log.NewStdLogger(nil)

	// 创建带追踪的 Cron 服务
	cronServer := server.NewCronServer(logger)

	// 方式 1: 添加简单任务 (自动追踪)
	// 已在 NewCronServer 中注册示例任务

	// 方式 2: 添加带上下文的任务
	_, err := cronServer.AddTracedJob(
		"0 */1 * * * *", // 每分钟执行
		"user-cleanup",  // 任务名称
		func(ctx context.Context) error {
			// ctx 包含追踪信息
			log.Info("Cleaning up inactive users...")

			// 可以将 ctx 传递给其他函数以保持追踪链
			return cleanupInactiveUsers(ctx)
		},
	)

	if err != nil {
		log.Errorf("Failed to add cron job: %v", err)
	}

	// 启动 Cron 服务
	ctx := context.Background()
	if err := cronServer.Start(ctx); err != nil {
		log.Errorf("Failed to start cron server: %v", err)
	}

	// 在 Jaeger UI 中可以看到:
	// Service: helloworld-cron
	// Operations: cron.server.start, cron.job.execute
	// Attributes: job.name, job.spec, component
}

// Example 5: 业务逻辑中的自定义追踪
func BusinessLogicTracingExample(ctx context.Context, userID string, orderID string) error {
	// 创建自定义追踪器
	tracer := otel.Tracer("helloworld-business")

	// 开始一个新的 span
	ctx, span := tracer.Start(ctx, "order.process",
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithAttributes(
			attribute.String("user.id", userID),
			attribute.String("order.id", orderID),
		),
	)
	defer span.End()

	// 添加事件标记
	span.AddEvent("validation.started")

	// 执行业务逻辑
	if err := validateOrder(ctx, orderID); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "order validation failed")
		return err
	}

	span.AddEvent("validation.completed")

	// 添加更多属性
	span.SetAttributes(
		attribute.Float64("order.amount", 199.99),
		attribute.String("payment.method", "credit_card"),
	)

	// 调用子函数 (会创建子 span)
	if err := processPayment(ctx, orderID); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "payment processing failed")
		return err
	}

	span.SetStatus(codes.Ok, "order processed successfully")
	return nil
}

// Example 6: 嵌套追踪 - 父子关系
func ParentChildTracingExample(ctx context.Context) error {
	tracer := otel.Tracer("helloworld-business")

	// 父 span
	ctx, parentSpan := tracer.Start(ctx, "order.fulfill")
	defer parentSpan.End()

	parentSpan.AddEvent("fulfillment.started")

	// 子操作 1: 库存检查
	if err := checkInventory(ctx); err != nil {
		parentSpan.RecordError(err)
		return err
	}

	// 子操作 2: 创建发货单
	if err := createShipment(ctx); err != nil {
		parentSpan.RecordError(err)
		return err
	}

	// 子操作 3: 发送通知
	if err := sendNotification(ctx); err != nil {
		// 通知失败不影响主流程
		parentSpan.AddEvent("notification.failed", trace.WithAttributes(
			attribute.String("error", err.Error()),
		))
	}

	parentSpan.SetStatus(codes.Ok, "fulfillment completed")
	return nil
}

// Example 7: 跨多个组件的完整追踪链
func FullTraceChainExample(ctx context.Context, userID string) error {
	// 1. HTTP 请求到达 (由 HTTP middleware 自动创建 span)
	tracer := otel.Tracer("helloworld-business")

	// 2. 业务逻辑处理
	ctx, span := tracer.Start(ctx, "user.get_profile")
	defer span.End()

	span.SetAttributes(attribute.String("user.id", userID))

	// 3. SQL 查询 (会创建 helloworld-sql service 的 span)
	sqlWriter := sqllogger.NewWriter("logs/sql")
	query := fmt.Sprintf("SELECT * FROM users WHERE id = '%s'", userID)
	_, _ = sqlWriter.WriteWithContext(ctx, []byte(query))

	// 4. 可能触发缓存操作
	if err := getCachedData(ctx, userID); err != nil {
		span.AddEvent("cache.miss")
	}

	// 5. 调用外部 API (如果配置了 otelhttp)
	// httpClient with otelhttp.NewTransport will propagate trace context

	span.SetStatus(codes.Ok, "profile retrieved")
	return nil
}

// Example 8: 错误处理和追踪
func ErrorHandlingTracingExample(ctx context.Context) error {
	tracer := otel.Tracer("helloworld-business")

	ctx, span := tracer.Start(ctx, "risky.operation")
	defer span.End()

	// 捕获 panic
	defer func() {
		if r := recover(); r != nil {
			err := fmt.Errorf("panic recovered: %v", r)
			span.RecordError(err)
			span.SetStatus(codes.Error, "operation panicked")
		}
	}()

	// 模拟可能出错的操作
	if err := riskyOperation(ctx); err != nil {
		// 记录错误到 span
		span.RecordError(err)

		// 设置错误状态
		span.SetStatus(codes.Error, err.Error())

		// 添加额外的错误上下文
		span.SetAttributes(
			attribute.String("error.type", "database_error"),
			attribute.Int("error.code", 500),
		)

		return err
	}

	span.SetStatus(codes.Ok, "operation succeeded")
	return nil
}

// Example 9: 异步操作追踪
func AsyncOperationTracingExample(ctx context.Context) {
	tracer := otel.Tracer("helloworld-business")

	ctx, span := tracer.Start(ctx, "async.trigger")
	defer span.End()

	// 启动异步任务，传递追踪上下文
	go func(ctx context.Context) {
		// 在 goroutine 中创建新的 span
		_, asyncSpan := tracer.Start(ctx, "async.worker",
			trace.WithAttributes(
				attribute.String("worker.type", "background"),
			),
		)
		defer asyncSpan.End()

		// 执行异步工作
		time.Sleep(100 * time.Millisecond)
		asyncSpan.AddEvent("work.completed")
	}(ctx)

	span.AddEvent("async.task.triggered")
}

// Example 10: 综合示例 - 完整的业务场景
func ComprehensiveExample() {
	// 初始化追踪
	_ = InitializeTracingExample()

	// 模拟 HTTP 请求上下文
	ctx := context.Background()

	// 场景: 用户下单流程
	tracer := otel.Tracer("helloworld-business")
	ctx, span := tracer.Start(ctx, "order.create",
		trace.WithAttributes(
			attribute.String("service.name", "order-service"),
		),
	)
	defer span.End()

	userID := "user-123"
	orderID := "order-456"

	// 1. 验证用户
	span.AddEvent("user.validation.started")
	// SQL 查询会自动追踪到 helloworld-sql
	sqlWriter := sqllogger.NewWriter("logs/sql")
	_, _ = sqlWriter.WriteWithContext(ctx, []byte(
		fmt.Sprintf("SELECT * FROM users WHERE id = '%s'", userID),
	))
	span.AddEvent("user.validation.completed")

	// 2. 检查库存
	if err := checkInventory(ctx); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "insufficient inventory")
		return
	}

	// 3. 创建订单
	span.AddEvent("order.creation.started")
	_, _ = sqlWriter.WriteWithContext(ctx, []byte(
		fmt.Sprintf("INSERT INTO orders (id, user_id, status) VALUES ('%s', '%s', 'pending')", orderID, userID),
	))
	span.AddEvent("order.creation.completed")

	// 4. 处理支付
	if err := processPayment(ctx, orderID); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "payment failed")
		return
	}

	// 5. 触发后台任务 (Cron)
	// 实际应用中，这可能是由 Cron 定时触发
	span.AddEvent("background.task.scheduled")

	span.SetAttributes(
		attribute.String("order.id", orderID),
		attribute.String("order.status", "completed"),
	)
	span.SetStatus(codes.Ok, "order created successfully")

	log.Info("Order created and traced successfully!")
}

// 辅助函数

func cleanupInactiveUsers(ctx context.Context) error {
	tracer := otel.Tracer("helloworld-cron")
	_, span := tracer.Start(ctx, "cleanup.inactive_users")
	defer span.End()

	// 模拟清理逻辑
	sqlWriter := sqllogger.NewWriter("logs/sql")
	_, _ = sqlWriter.WriteWithContext(ctx, []byte(
		"DELETE FROM users WHERE last_login < NOW() - INTERVAL '90 days'",
	))

	span.SetStatus(codes.Ok, "cleanup completed")
	return nil
}

func validateOrder(ctx context.Context, orderID string) error {
	tracer := otel.Tracer("helloworld-business")
	_, span := tracer.Start(ctx, "validate.order")
	defer span.End()

	span.SetAttributes(attribute.String("order.id", orderID))
	// 验证逻辑
	span.SetStatus(codes.Ok, "validation passed")
	return nil
}

func processPayment(ctx context.Context, orderID string) error {
	tracer := otel.Tracer("helloworld-business")
	_, span := tracer.Start(ctx, "payment.process")
	defer span.End()

	span.SetAttributes(
		attribute.String("order.id", orderID),
		attribute.String("payment.gateway", "stripe"),
	)

	// 支付处理逻辑
	time.Sleep(50 * time.Millisecond) // 模拟网络延迟

	span.SetStatus(codes.Ok, "payment processed")
	return nil
}

func checkInventory(ctx context.Context) error {
	tracer := otel.Tracer("helloworld-business")
	_, span := tracer.Start(ctx, "inventory.check")
	defer span.End()

	// 检查库存逻辑
	span.SetAttributes(attribute.Int("inventory.available", 10))
	span.SetStatus(codes.Ok, "inventory sufficient")
	return nil
}

func createShipment(ctx context.Context) error {
	tracer := otel.Tracer("helloworld-business")
	_, span := tracer.Start(ctx, "shipment.create")
	defer span.End()

	span.SetAttributes(attribute.String("carrier", "fedex"))
	span.SetStatus(codes.Ok, "shipment created")
	return nil
}

func sendNotification(ctx context.Context) error {
	tracer := otel.Tracer("helloworld-business")
	_, span := tracer.Start(ctx, "notification.send")
	defer span.End()

	span.SetAttributes(attribute.String("channel", "email"))
	span.SetStatus(codes.Ok, "notification sent")
	return nil
}

func getCachedData(ctx context.Context, key string) error {
	tracer := otel.Tracer("helloworld-business")
	_, span := tracer.Start(ctx, "cache.get")
	defer span.End()

	span.SetAttributes(
		attribute.String("cache.key", key),
		attribute.String("cache.backend", "redis"),
	)

	// 模拟缓存未命中
	err := fmt.Errorf("cache miss")
	span.RecordError(err)
	span.SetStatus(codes.Error, "cache miss")
	return err
}

func riskyOperation(ctx context.Context) error {
	tracer := otel.Tracer("helloworld-business")
	_, span := tracer.Start(ctx, "risky.execute")
	defer span.End()

	// 模拟可能失败的操作
	// return fmt.Errorf("simulated error")

	span.SetStatus(codes.Ok, "operation succeeded")
	return nil
}
