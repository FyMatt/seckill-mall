CREATE DATABASE IF NOT EXISTS seckill_mall DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE seckill_mall;

DROP TABLE IF EXISTS `t_user`;
CREATE TABLE `t_user` (
                          `id` bigint NOT NULL AUTO_INCREMENT COMMENT '用户ID',
                          `phone` varchar(20) NOT NULL COMMENT '手机号',
                          `password` varchar(128) NOT NULL COMMENT '加密密码',
                          `nickname` varchar(64) DEFAULT NULL COMMENT '昵称',
                          `avatar` varchar(255) DEFAULT NULL COMMENT '头像地址',
                          `status` tinyint NOT NULL DEFAULT '0' COMMENT '账号状态：0-正常 1-禁用',
                          `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
                          `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
                          `is_deleted` tinyint NOT NULL DEFAULT '0' COMMENT '软删除：0-未删除 1-已删除',
                          PRIMARY KEY (`id`),
                          UNIQUE KEY `uk_phone` (`phone`),
                          KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='C端用户表';

DROP TABLE IF EXISTS `t_user_address`;
CREATE TABLE `t_user_address` (
                                  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '地址ID',
                                  `user_id` bigint NOT NULL COMMENT '所属用户ID',
                                  `receiver` varchar(32) NOT NULL COMMENT '收货人姓名',
                                  `phone` varchar(20) NOT NULL COMMENT '收货人手机号',
                                  `province` varchar(32) NOT NULL COMMENT '省份',
                                  `city` varchar(32) NOT NULL COMMENT '城市',
                                  `district` varchar(32) NOT NULL COMMENT '区县',
                                  `detail_address` varchar(255) NOT NULL COMMENT '详细地址',
                                  `is_default` tinyint NOT NULL DEFAULT '0' COMMENT '是否默认地址：0-否 1-是',
                                  `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
                                  `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
                                  `is_deleted` tinyint NOT NULL DEFAULT '0' COMMENT '软删除',
                                  PRIMARY KEY (`id`),
                                  KEY `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户收货地址表';

DROP TABLE IF EXISTS `t_product`;
CREATE TABLE `t_product` (
                             `id` bigint NOT NULL AUTO_INCREMENT COMMENT '商品ID',
                             `name` varchar(128) NOT NULL COMMENT '商品名称',
                             `main_image` varchar(255) NOT NULL COMMENT '商品主图',
                             `sub_images` text COMMENT '商品详情图JSON数组',
                             `price` decimal(10,2) NOT NULL COMMENT '商品原价',
                             `stock` int NOT NULL DEFAULT '0' COMMENT '商品总库存',
                             `detail` text COMMENT '商品详情描述',
                             `status` tinyint NOT NULL DEFAULT '0' COMMENT '商品状态：0-下架 1-上架',
                             `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
                             `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
                             `is_deleted` tinyint NOT NULL DEFAULT '0' COMMENT '软删除',
                             PRIMARY KEY (`id`),
                             KEY `idx_name` (`name`),
                             KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='商品表';

DROP TABLE IF EXISTS `t_seckill_activity`;
CREATE TABLE `t_seckill_activity` (
                                      `id` bigint NOT NULL AUTO_INCREMENT COMMENT '活动ID',
                                      `product_id` bigint NOT NULL COMMENT '关联商品ID',
                                      `name` varchar(128) NOT NULL COMMENT '活动名称',
                                      `seckill_price` decimal(10,2) NOT NULL COMMENT '秒杀价格',
                                      `total_stock` int NOT NULL DEFAULT '0' COMMENT '活动总库存',
                                      `available_stock` int NOT NULL DEFAULT '0' COMMENT '可用库存',
                                      `limit_count` int NOT NULL DEFAULT '1' COMMENT '单用户限购数量',
                                      `start_time` datetime NOT NULL COMMENT '活动开始时间',
                                      `end_time` datetime NOT NULL COMMENT '活动结束时间',
                                      `status` tinyint NOT NULL DEFAULT '0' COMMENT '活动状态：0-未上线 1-已上线 2-已结束',
                                      `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
                                      `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
                                      `is_deleted` tinyint NOT NULL DEFAULT '0' COMMENT '软删除',
                                      PRIMARY KEY (`id`),
                                      KEY `idx_product_id` (`product_id`),
                                      KEY `idx_start_time` (`start_time`),
                                      KEY `idx_end_time` (`end_time`),
                                      KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='秒杀活动表';

DROP TABLE IF EXISTS `t_order`;
CREATE TABLE `t_order` (
                           `id` bigint NOT NULL AUTO_INCREMENT COMMENT '订单ID',
                           `order_no` varchar(64) NOT NULL COMMENT '订单号',
                           `user_id` bigint NOT NULL COMMENT '下单用户ID',
                           `activity_id` bigint DEFAULT NULL COMMENT '关联秒杀活动ID',
                           `product_id` bigint NOT NULL COMMENT '商品ID',
                           `product_name` varchar(128) NOT NULL COMMENT '商品名称',
                           `product_image` varchar(255) NOT NULL COMMENT '商品主图',
                           `original_price` decimal(10,2) NOT NULL COMMENT '商品原价',
                           `pay_price` decimal(10,2) NOT NULL COMMENT '实付金额',
                           `receiver` varchar(32) NOT NULL COMMENT '收货人',
                           `receiver_phone` varchar(20) NOT NULL COMMENT '收货人手机号',
                           `receiver_address` varchar(255) NOT NULL COMMENT '收货地址',
                           `status` tinyint NOT NULL DEFAULT '0' COMMENT '订单状态：0-待支付 1-已支付 2-已发货 3-已完成 4-已取消 5-已退款',
                           `pay_time` datetime DEFAULT NULL COMMENT '支付时间',
                           `delivery_time` datetime DEFAULT NULL COMMENT '发货时间',
                           `finish_time` datetime DEFAULT NULL COMMENT '完成时间',
                           `cancel_time` datetime DEFAULT NULL COMMENT '取消时间',
                           `logistics_company` varchar(64) DEFAULT NULL COMMENT '物流公司',
                           `logistics_no` varchar(64) DEFAULT NULL COMMENT '物流单号',
                           `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
                           `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
                           `is_deleted` tinyint NOT NULL DEFAULT '0' COMMENT '软删除',
                           PRIMARY KEY (`id`),
                           UNIQUE KEY `uk_order_no` (`order_no`),
                           KEY `idx_user_id` (`user_id`),
                           KEY `idx_activity_id` (`activity_id`),
                           KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='订单表';

DROP TABLE IF EXISTS `t_admin`;
CREATE TABLE `t_admin` (
                           `id` bigint NOT NULL AUTO_INCREMENT COMMENT '管理员ID',
                           `username` varchar(64) NOT NULL COMMENT '登录账号',
                           `password` varchar(128) NOT NULL COMMENT '加密密码',
                           `real_name` varchar(32) DEFAULT NULL COMMENT '真实姓名',
                           `phone` varchar(20) DEFAULT NULL COMMENT '手机号',
                           `status` tinyint NOT NULL DEFAULT '0' COMMENT '账号状态：0-正常 1-禁用',
                           `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
                           `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
                           `is_deleted` tinyint NOT NULL DEFAULT '0' COMMENT '软删除',
                           PRIMARY KEY (`id`),
                           UNIQUE KEY `uk_username` (`username`),
                           KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='后台管理员表';

DROP TABLE IF EXISTS `t_role`;
CREATE TABLE `t_role` (
                          `id` bigint NOT NULL AUTO_INCREMENT COMMENT '角色ID',
                          `name` varchar(64) NOT NULL COMMENT '角色名称',
                          `description` varchar(255) DEFAULT NULL COMMENT '角色描述',
                          `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
                          `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
                          `is_deleted` tinyint NOT NULL DEFAULT '0' COMMENT '软删除',
                          PRIMARY KEY (`id`),
                          UNIQUE KEY `uk_name` (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='角色表';

DROP TABLE IF EXISTS `t_permission`;
CREATE TABLE `t_permission` (
                                `id` bigint NOT NULL AUTO_INCREMENT COMMENT '权限ID',
                                `parent_id` bigint NOT NULL DEFAULT '0' COMMENT '父权限ID',
                                `name` varchar(64) NOT NULL COMMENT '权限名称',
                                `permission_key` varchar(128) NOT NULL COMMENT '权限标识',
                                `type` tinyint NOT NULL COMMENT '权限类型：1-菜单 2-按钮',
                                `sort` int NOT NULL DEFAULT '0' COMMENT '排序号',
                                `icon` varchar(128) DEFAULT NULL COMMENT '菜单图标',
                                `path` varchar(255) DEFAULT NULL COMMENT '前端路由地址',
                                `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
                                `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
                                `is_deleted` tinyint NOT NULL DEFAULT '0' COMMENT '软删除',
                                PRIMARY KEY (`id`),
                                UNIQUE KEY `uk_permission_key` (`permission_key`),
                                KEY `idx_parent_id` (`parent_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='权限表';

DROP TABLE IF EXISTS `t_admin_role`;
CREATE TABLE `t_admin_role` (
                                `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键ID',
                                `admin_id` bigint NOT NULL COMMENT '管理员ID',
                                `role_id` bigint NOT NULL COMMENT '角色ID',
                                `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
                                PRIMARY KEY (`id`),
                                UNIQUE KEY `uk_admin_role` (`admin_id`,`role_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='管理员-角色关联表';

DROP TABLE IF EXISTS `t_role_permission`;
CREATE TABLE `t_role_permission` (
                                     `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键ID',
                                     `role_id` bigint NOT NULL COMMENT '角色ID',
                                     `permission_id` bigint NOT NULL COMMENT '权限ID',
                                     `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
                                     PRIMARY KEY (`id`),
                                     UNIQUE KEY `uk_role_permission` (`role_id`,`permission_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='角色-权限关联表';

INSERT INTO `t_admin` (`username`, `password`, `real_name`, `status`) VALUES
    ('admin', '$2a$10$ThfsjS5BoI5Y7qxz8K9r5eTfT/JcI30k1jvQ4BtIR5VQV0WPipxRS', '超级管理员', 0);

INSERT INTO `t_role` (`name`, `description`) VALUES ('超级管理员', '系统最高权限角色');

INSERT INTO `t_admin_role` (`admin_id`, `role_id`) VALUES (1, 1);
