USE `checkout`;
drop table if exists order_outbox;
CREATE TABLE order_outbox (
                                id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '自增主键',

                                message_id BIGINT NOT NULL COMMENT '全局唯一消息ID（强烈建议用雪花ID或UUID）',
                                biz_type VARCHAR(32) NOT NULL COMMENT '业务类型：SECKILL_ORDER_CREATE',
                                biz_key VARCHAR(64) NOT NULL COMMENT '业务唯一键，如 userId+skuId',

                                topic VARCHAR(128) NOT NULL COMMENT 'MQ Topic',
                                tag VARCHAR(64) DEFAULT NULL COMMENT 'MQ Tag（可选）',

                                payload JSON NOT NULL COMMENT '消息体（订单创建所需数据）',

                                status TINYINT NOT NULL COMMENT '0=待发送 1=发送中 2=已处理',
                                retry_count INT NOT NULL DEFAULT 0 COMMENT '发送重试次数',

                                created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
                                updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

                                UNIQUE KEY uk_message_id (message_id),
                                KEY idx_status_retry (status, retry_count),
                                KEY idx_biz_key (biz_key)
) COMMENT='MQ消息发送表（Outbox）';

USE `order`;
drop table if exists order_inbox;
CREATE TABLE order_inbox (
                                     id BIGINT PRIMARY KEY AUTO_INCREMENT COMMENT '自增主键',

                                     message_id BIGINT NOT NULL COMMENT '生产者的消息ID（全局唯一）',
                                     producer_service VARCHAR(64) NOT NULL COMMENT '生产者服务名，如 checkout-service',
                                     event_type VARCHAR(64) NOT NULL COMMENT '事件类型，如 ORDER_CREATE_REQUEST',

                                     payload JSON NOT NULL COMMENT '原始消息体（用于审计或重放）',

                                     status TINYINT NOT NULL DEFAULT 0 COMMENT '0=已处理（幂等标记）',

                                     created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
                                     updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

                                     UNIQUE KEY uk_message_id (message_id),          -- ⭐ 核心：保证消息只处理一次
                                     KEY idx_producer_event (producer_service, event_type)
) COMMENT='订单服务消息消费记录表（Inbox，用于幂等）';