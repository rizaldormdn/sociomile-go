CREATE TABLE `tenants` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `name` VARCHAR(255) NOT NULL,
    `status` ENUM('active', 'inactive') DEFAULT 'active' COMMENT 'Status tenant',
    `created_at` DATETIME(3) DEFAULT NULL,
    `updated_at` DATETIME(3) DEFAULT NULL,
    PRIMARY KEY (`id`),
    INDEX `idx_status` (`status`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE `users` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `tenant_id` BIGINT UNSIGNED NOT NULL,
    `email` VARCHAR(191) NOT NULL,
    `password` VARCHAR(255) NOT NULL,
    `username` VARCHAR(100) NOT NULL,
    `role` ENUM('admin', 'agent') NOT NULL,
    `status` ENUM('active', 'inactive') DEFAULT 'active',
    `last_seen_at` DATETIME(3) DEFAULT NULL,
    `created_at` DATETIME(3) DEFAULT NULL,
    `updated_at` DATETIME(3) DEFAULT NULL,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uni_users_email` (`email`),
    KEY `idx_users_tenant_id` (`tenant_id`),
    KEY `idx_users_tenant_role_status` (`tenant_id`, `role`, `status`),
    CONSTRAINT `fk_users_tenant` FOREIGN KEY (`tenant_id`) REFERENCES `tenants` (`id`) ON DELETE CASCADE
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;


CREATE TABLE `customers` (
    `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `tenant_id`   BIGINT UNSIGNED NOT NULL,
    `external_id` VARCHAR(255) NOT NULL,
    `name`        VARCHAR(255) DEFAULT NULL,
    `channel`     VARCHAR(50) NOT NULL,
    `created_at`  DATETIME(3) DEFAULT NULL,
    `updated_at`  DATETIME(3) DEFAULT NULL,

    PRIMARY KEY (`id`),

-- Identitas customer = kombinasi tenant + external_id + channel
UNIQUE KEY `uni_tenant_external_channel` (
    `tenant_id`,
    `external_id`,
    `channel`
),
CONSTRAINT `fk_customers_tenant`
        FOREIGN KEY (`tenant_id`) REFERENCES `tenants` (`id`) ON DELETE CASCADE

) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;


CREATE TABLE `conversations` (
    `id`                BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `tenant_id`         BIGINT UNSIGNED NOT NULL,
    `customer_id`       BIGINT UNSIGNED NOT NULL,
    `status`            ENUM('open', 'assigned', 'closed') DEFAULT 'open',
    `assigned_agent_id` BIGINT UNSIGNED DEFAULT NULL,
    `unread_count`      INT DEFAULT 0,
    `last_message_at`   DATETIME(3) DEFAULT NULL,
    `created_at`        DATETIME(3) DEFAULT NULL,
    `updated_at`        DATETIME(3) DEFAULT NULL,

    PRIMARY KEY (`id`),

-- Index untuk lookup customer punya conversation apa (dipakai FindOrCreateConversation)


KEY `idx_conversations_customer_id` (`customer_id`),
-- Composite index untuk FindAll admin:
-- WHERE tenant_id = ? [AND status = ?]
-- ORDER BY last_message_at DESC
-- Urutan kolom: tenant_id dulu (equality), lalu status (equality opsional),
-- lalu last_message_at (range/sort) — sesuai aturan "equality first, range last"
KEY `idx_conv_tenant_status_msg` (
    `tenant_id`,
    `status`,
    `last_message_at` DESC
),
-- Composite index untuk FindAll agent:
-- WHERE tenant_id = ? AND assigned_agent_id = ?
-- ORDER BY last_message_at DESC
-- Menggantikan idx_conversations_status_agent (yang tidak ada tenant_id)
-- dan idx_conversations_assigned_agent (single column)
KEY `idx_conv_tenant_agent_msg` (
    `tenant_id`,
    `assigned_agent_id`,
    `last_message_at` DESC
),
-- Composite index untuk FindByID dan AssignAgent:
-- WHERE tenant_id = ? AND id = ?
-- Membantu query yang filter by tenant + id sekaligus
KEY `idx_conv_tenant_id` (`tenant_id`, `id`),
-- Foreign keys
CONSTRAINT `fk_conversations_tenant`   FOREIGN KEY (`tenant_id`)         REFERENCES `tenants`   (`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_conversations_customer` FOREIGN KEY (`customer_id`)        REFERENCES `customers` (`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_conversations_agent`    FOREIGN KEY (`assigned_agent_id`)  REFERENCES `users`     (`id`) ON DELETE SET NULL

) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;


CREATE TABLE `messages` (
    `id`              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `conversation_id` BIGINT UNSIGNED NOT NULL,
    `sender_type`     ENUM('customer', 'agent') NOT NULL,
    `sender_id`       BIGINT UNSIGNED DEFAULT NULL,
    `message`         TEXT NOT NULL,
    `message_type`    VARCHAR(50) NOT NULL DEFAULT 'text',
    `is_read`         TINYINT(1) DEFAULT 0,
    `created_at`      DATETIME(3) DEFAULT NULL,
    `updated_at`      DATETIME(3) DEFAULT NULL,

    PRIMARY KEY (`id`),

-- Cover FindMessages: WHERE conversation_id = ? ORDER BY created_at ASC
-- Cover ROW_NUMBER() subquery di FindAll: PARTITION BY conversation_id ORDER BY created_at DESC
-- Juga otomatis cover query WHERE conversation_id = ? saja (prefix rule)
-- → menggantikan idx_messages_conversation_id yang redundant
KEY `idx_messages_conversation_created` (
    `conversation_id`,
    `created_at`
),

-- Cover MarkAsRead: WHERE conversation_id = ? AND sender_type = 'customer' AND is_read = 0


KEY `idx_messages_conv_read_type` (`conversation_id`, `is_read`, `sender_type`),

    CONSTRAINT `fk_messages_conversation`
        FOREIGN KEY (`conversation_id`) REFERENCES `conversations` (`id`) ON DELETE CASCADE

) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;


CREATE TABLE `tickets` (
    `id`                BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `tenant_id`         BIGINT UNSIGNED NOT NULL,
    `conversation_id`   BIGINT UNSIGNED NOT NULL,
    `title`             VARCHAR(255) NOT NULL,
    `description`       TEXT DEFAULT NULL,
    `status`            ENUM('open', 'in_progress', 'resolved', 'closed') DEFAULT 'open',
    `priority`          ENUM('low', 'medium', 'high') DEFAULT 'medium',
    `assigned_agent_id` BIGINT UNSIGNED DEFAULT NULL,
    `created_at`        DATETIME(3) DEFAULT NULL,
    `updated_at`        DATETIME(3) DEFAULT NULL,

    PRIMARY KEY (`id`),

-- Enforce business rule: 1 conversation maksimal 1 ticket
-- Juga mempercepat FindByConversationID
UNIQUE KEY `uni_tickets_conversation_id` (`conversation_id`),

-- Composite index untuk FindAll:
-- WHERE tenant_id = ? ORDER BY created_at DESC
KEY `idx_tickets_tenant_created` ( `tenant_id`, `created_at` DESC ),

-- Composite index untuk filter by status (misal: list ticket open):
-- WHERE tenant_id = ? AND status = ?
KEY `idx_tickets_tenant_status` (`tenant_id`, `status`),

-- Composite index untuk filter by agent:
-- WHERE tenant_id = ? AND assigned_agent_id = ?
KEY `idx_tickets_tenant_agent` ( `tenant_id`, `assigned_agent_id` ),

-- Foreign keys


CONSTRAINT `fk_tickets_tenant`       FOREIGN KEY (`tenant_id`)         REFERENCES `tenants`       (`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_tickets_conversation` FOREIGN KEY (`conversation_id`)   REFERENCES `conversations` (`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_tickets_agent`        FOREIGN KEY (`assigned_agent_id`) REFERENCES `users`         (`id`) ON DELETE SET NULL

) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE `activity_logs` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `tenant_id` BIGINT UNSIGNED NOT NULL,
    `event_type` VARCHAR(100) NOT NULL,
    `actor_id` BIGINT UNSIGNED DEFAULT NULL,
    `actor_role` VARCHAR(50) DEFAULT NULL,
    `data` JSON DEFAULT NULL,
    `created_at` DATETIME(3) DEFAULT NULL,
    PRIMARY KEY (`id`),
    KEY `idx_activity_tenant` (`tenant_id`),
    KEY `idx_activity_event_type` (`event_type`),
    KEY `idx_activity_created_at` (`created_at`),
    CONSTRAINT `fk_activity_tenant` FOREIGN KEY (`tenant_id`) REFERENCES `tenants` (`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_activity_actor` FOREIGN KEY (`actor_id`) REFERENCES `users` (`id`) ON DELETE SET NULL
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;

CREATE TABLE `refresh_tokens` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `user_id` BIGINT UNSIGNED NOT NULL,
    `tenant_id` BIGINT UNSIGNED NOT NULL,
    `token` VARCHAR(64) NOT NULL,
    `expires_at` DATETIME(3) NOT NULL,
    `created_at` DATETIME(3) DEFAULT NULL,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uni_refresh_tokens_token` (`token`),
    KEY `idx_refresh_tokens_user_id` (`user_id`),
    KEY `idx_refresh_tokens_expires_at` (`expires_at`),
    CONSTRAINT `fk_refresh_tokens_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
    CONSTRAINT `fk_refresh_tokens_tenant` FOREIGN KEY (`tenant_id`) REFERENCES `tenants` (`id`) ON DELETE CASCADE
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_0900_ai_ci;