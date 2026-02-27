-- Tenants
INSERT INTO
    `tenants` (
        `id`,
        `name`,
        `status`,
        `created_at`,
        `updated_at`
    )
VALUES (
        1,
        'Sociomile Demo',
        'active',
        NOW(),
        NOW()
    ),
    (
        2,
        'Acme Corp',
        'active',
        NOW(),
        NOW()
    );

-- Users (password: password123)
INSERT INTO
    `users` (
        `id`,
        `tenant_id`,
        `email`,
        `password`,
        `username`,
        `role`,
        `status`,
        `created_at`,
        `updated_at`
    )
VALUES (
        1,
        1,
        'admin@sociomile.com',
        '$2a$10$wNNYBpVXudor2rH6I7cNV.sk6FMFR2EPDW9/G5QWCU0MV1czdn6ce',
        'superadmin',
        'admin',
        'active',
        NOW(),
        NOW()
    ),
    (
        2,
        1,
        'agent1@sociomile.com',
        '$2a$10$wNNYBpVXudor2rH6I7cNV.sk6FMFR2EPDW9/G5QWCU0MV1czdn6ce',
        'Budi',
        'agent',
        'active',
        NOW(),
        NOW()
    ),
    (
        3,
        1,
        'agent2@sociomile.com',
        '$2a$10$wNNYBpVXudor2rH6I7cNV.sk6FMFR2EPDW9/G5QWCU0MV1czdn6ce',
        'Sari',
        'agent',
        'active',
        NOW(),
        NOW()
    ),
    (
        4,
        1,
        'agent3@sociomile.com',
        '$2a$10$wNNYBpVXudor2rH6I7cNV.sk6FMFR2EPDW9/G5QWCU0MV1czdn6ce',
        'Doni',
        'agent',
        'inactive',
        NOW(),
        NOW()
    ),
    (
        5,
        2,
        'admin@acme.com',
        '$2a$10$wNNYBpVXudor2rH6I7cNV.sk6FMFR2EPDW9/G5QWCU0MV1czdn6ce',
        'acmeadmin',
        'admin',
        'active',
        NOW(),
        NOW()
    ),
    (
        6,
        2,
        'agent@acme.com',
        '$2a$10$wNNYBpVXudor2rH6I7cNV.sk6FMFR2EPDW9/G5QWCU0MV1czdn6ce',
        'Rina',
        'agent',
        'active',
        NOW(),
        NOW()
    );

-- Customers
INSERT INTO
    `customers` (
        `id`,
        `tenant_id`,
        `external_id`,
        `name`,
        `channel`,
        `created_at`,
        `updated_at`
    )
VALUES (
        1,
        1,
        '628111111111',
        'Andi Pratama',
        'whatsapp',
        NOW(),
        NOW()
    ),
    (
        2,
        1,
        '628222222222',
        'Dewi Lestari',
        'whatsapp',
        NOW(),
        NOW()
    ),
    (
        3,
        1,
        'rizkyy',
        'Rizky Fajar',
        'instagram',
        NOW(),
        NOW()
    ),
    (
        4,
        1,
        'budi@gmail.com',
        'Budi Santoso',
        'email',
        NOW(),
        NOW()
    ),
    (
        5,
        1,
        '628333333333',
        'Siti Rahma',
        'whatsapp',
        NOW(),
        NOW()
    ),
    (
        6,
        2,
        '628444444444',
        'Hendra Wijaya',
        'whatsapp',
        NOW(),
        NOW()
    );

-- Conversations
INSERT INTO
    `conversations` (
        `id`,
        `tenant_id`,
        `customer_id`,
        `status`,
        `assigned_agent_id`,
        `unread_count`,
        `last_message_at`,
        `created_at`,
        `updated_at`
    )
VALUES (
        1,
        1,
        1,
        'assigned',
        2,
        2,
        NOW(),
        NOW(),
        NOW()
    ),
    (
        2,
        1,
        2,
        'open',
        NULL,
        3,
        NOW(),
        NOW(),
        NOW()
    ),
    (
        3,
        1,
        3,
        'assigned',
        3,
        0,
        NOW(),
        NOW(),
        NOW()
    ),
    (
        4,
        1,
        4,
        'closed',
        2,
        0,
        NOW(),
        NOW(),
        NOW()
    ),
    (
        5,
        1,
        5,
        'open',
        NULL,
        1,
        NOW(),
        NOW(),
        NOW()
    ),
    (
        6,
        2,
        6,
        'assigned',
        6,
        0,
        NOW(),
        NOW(),
        NOW()
    );

-- Messages
INSERT INTO
    `messages` (
        `id`,
        `conversation_id`,
        `sender_type`,
        `sender_id`,
        `message`,
        `message_type`,
        `is_read`,
        `created_at`,
        `updated_at`
    )
VALUES (
        1,
        1,
        'customer',
        NULL,
        'Halo, saya mau tanya soal produk',
        'text',
        1,
        NOW(),
        NOW()
    ),
    (
        2,
        1,
        'agent',
        2,
        'Halo kak, ada yang bisa kami bantu?',
        'text',
        1,
        NOW(),
        NOW()
    ),
    (
        3,
        1,
        'customer',
        NULL,
        'Apakah ada promo bulan ini?',
        'text',
        0,
        NOW(),
        NOW()
    ),
    (
        4,
        1,
        'customer',
        NULL,
        'Mohon dibalas ya',
        'text',
        0,
        NOW(),
        NOW()
    ),
    (
        5,
        2,
        'customer',
        NULL,
        'Selamat pagi, mau komplain nih',
        'text',
        0,
        NOW(),
        NOW()
    ),
    (
        6,
        2,
        'customer',
        NULL,
        'Orderan saya belum sampai',
        'text',
        0,
        NOW(),
        NOW()
    ),
    (
        7,
        2,
        'customer',
        NULL,
        'Sudah 3 hari lho',
        'text',
        0,
        NOW(),
        NOW()
    ),
    (
        8,
        3,
        'customer',
        NULL,
        'Hei, bisa bantu saya?',
        'text',
        1,
        NOW(),
        NOW()
    ),
    (
        9,
        3,
        'agent',
        3,
        'Tentu, dengan senang hati!',
        'text',
        1,
        NOW(),
        NOW()
    ),
    (
        10,
        3,
        'customer',
        NULL,
        'Terima kasih banyak',
        'text',
        1,
        NOW(),
        NOW()
    ),
    (
        11,
        4,
        'customer',
        NULL,
        'Permintaan refund saya bagaimana?',
        'text',
        1,
        NOW(),
        NOW()
    ),
    (
        12,
        4,
        'agent',
        2,
        'Sudah kami proses kak, mohon tunggu 3 hari kerja',
        'text',
        1,
        NOW(),
        NOW()
    ),
    (
        13,
        4,
        'customer',
        NULL,
        'Baik, terima kasih',
        'text',
        1,
        NOW(),
        NOW()
    ),
    (
        14,
        5,
        'customer',
        NULL,
        'Ada yang bisa bantu?',
        'text',
        0,
        NOW(),
        NOW()
    ),
    (
        15,
        6,
        'customer',
        NULL,
        'Halo, mau tanya stok barang',
        'text',
        1,
        NOW(),
        NOW()
    ),
    (
        16,
        6,
        'agent',
        6,
        'Halo kak, stok masih tersedia',
        'text',
        1,
        NOW(),
        NOW()
    );

-- Tickets
INSERT INTO
    `tickets` (
        `id`,
        `tenant_id`,
        `conversation_id`,
        `title`,
        `description`,
        `status`,
        `priority`,
        `assigned_agent_id`,
        `created_at`,
        `updated_at`
    )
VALUES (
        1,
        1,
        4,
        'Refund Request - Budi Santoso',
        'Customer meminta refund karena barang tidak sesuai deskripsi',
        'resolved',
        'high',
        2,
        NOW(),
        NOW()
    ),
    (
        2,
        1,
        1,
        'Promo Inquiry - Andi Pratama',
        'Customer menanyakan promo bulan ini',
        'open',
        'low',
        2,
        NOW(),
        NOW()
    );