/*
 Navicat Premium Dump SQL

 Source Server         : 本地
 Source Server Type    : MySQL
 Source Server Version : 80031 (8.0.31)
 Source Host           : localhost:3306
 Source Schema         : short_chain

 Target Server Type    : MySQL
 Target Server Version : 80031 (8.0.31)
 File Encoding         : 65001

 Date: 19/08/2025 18:38:32
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for access_logs
-- ----------------------------
DROP TABLE IF EXISTS `access_logs`;
CREATE TABLE `access_logs`  (
  `id` int NOT NULL AUTO_INCREMENT,
  `short_link_id` int NOT NULL COMMENT '短链ID',
  `ip` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '访问IP',
  `user_agent` text CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL COMMENT '用户代理',
  `referer` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT '' COMMENT '来源页面',
  `redirect_url` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT '' COMMENT '跳转的URL',
  `status` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '访问状态',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `remark` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `short_link_id`(`short_link_id` ASC) USING BTREE,
  INDEX `ip`(`ip` ASC) USING BTREE,
  INDEX `create_time`(`create_time` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 36 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '访问日志表' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of access_logs
-- ----------------------------
INSERT INTO `access_logs` VALUES (1, 1, '::1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 15:14:59', NULL);
INSERT INTO `access_logs` VALUES (2, 1, '::1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 15:17:10', NULL);
INSERT INTO `access_logs` VALUES (3, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 15:17:21', NULL);
INSERT INTO `access_logs` VALUES (4, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 15:17:28', NULL);
INSERT INTO `access_logs` VALUES (5, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 15:36:13', NULL);
INSERT INTO `access_logs` VALUES (6, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 15:44:57', NULL);
INSERT INTO `access_logs` VALUES (7, 1, '::1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 15:45:03', NULL);
INSERT INTO `access_logs` VALUES (8, 1, '::1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 15:45:06', NULL);
INSERT INTO `access_logs` VALUES (9, 1, '::1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 15:54:10', NULL);
INSERT INTO `access_logs` VALUES (10, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 15:54:15', NULL);
INSERT INTO `access_logs` VALUES (11, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 15:54:39', NULL);
INSERT INTO `access_logs` VALUES (12, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 15:57:50', NULL);
INSERT INTO `access_logs` VALUES (13, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 15:58:11', NULL);
INSERT INTO `access_logs` VALUES (14, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 15:58:23', NULL);
INSERT INTO `access_logs` VALUES (15, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 15:58:25', NULL);
INSERT INTO `access_logs` VALUES (16, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 15:59:27', NULL);
INSERT INTO `access_logs` VALUES (17, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 15:59:30', NULL);
INSERT INTO `access_logs` VALUES (18, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 16:00:06', NULL);
INSERT INTO `access_logs` VALUES (19, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', 'https://www.naproxy.com/zh/login/', 'success', '2025-08-19 16:00:17', NULL);
INSERT INTO `access_logs` VALUES (20, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 16:03:04', NULL);
INSERT INTO `access_logs` VALUES (21, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 16:06:50', NULL);
INSERT INTO `access_logs` VALUES (22, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 16:07:02', NULL);
INSERT INTO `access_logs` VALUES (23, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 16:07:17', NULL);
INSERT INTO `access_logs` VALUES (24, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 16:07:32', NULL);
INSERT INTO `access_logs` VALUES (25, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 16:07:33', NULL);
INSERT INTO `access_logs` VALUES (26, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', '', 'bot', '2025-08-19 16:07:35', NULL);
INSERT INTO `access_logs` VALUES (27, 1, '::1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36', '', '', 'bot', '2025-08-19 16:24:26', NULL);
INSERT INTO `access_logs` VALUES (28, 1, '::1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36', '', '', 'bot', '2025-08-19 16:24:31', NULL);
INSERT INTO `access_logs` VALUES (29, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1', '', '', 'bot', '2025-08-19 16:24:43', NULL);
INSERT INTO `access_logs` VALUES (30, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1', '', 'https://w.huoshen.me/', 'success', '2025-08-19 16:25:36', NULL);
INSERT INTO `access_logs` VALUES (31, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', 'https://www.naproxy.com/zh/login/', 'success', '2025-08-19 16:25:57', NULL);
INSERT INTO `access_logs` VALUES (32, 1, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1 Edg/139.0.0.0', '', 'https://w.huoshen.me/', 'success', '2025-08-19 16:26:18', NULL);
INSERT INTO `access_logs` VALUES (33, 2, '::1', 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.6 Mobile/15E148 Safari/604.1', '', 'http://proxy001.com/index/user/index', 'success', '2025-08-19 17:35:02', NULL);
INSERT INTO `access_logs` VALUES (34, 2, '::1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36', '', 'https://www.naproxy.com/zh/login/', 'success', '2025-08-19 17:35:29', NULL);
INSERT INTO `access_logs` VALUES (35, 3, '::1', 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/139.0.0.0 Safari/537.36 Edg/139.0.0.0', '', 'https://chat8.aichatos.xyz/#/chat/1745834512247', 'success', '2025-08-19 18:10:02', '{\"code\":\"RESERVED_IP_ADDRESS\",\"message\":\"You tried to look up a loopback IP address. This kind of IP address cannot be used to deduce geolocation data (learn more at https://en.wikipedia.org/wiki/Localhost).\",\"resolution\":\"If you got the address from a user request, you should consider the request as a threat. Otherwise, retry with a public and non-reserved IPv4 or IPv6 address.\"}');

-- ----------------------------
-- Table structure for admins
-- ----------------------------
DROP TABLE IF EXISTS `admins`;
CREATE TABLE `admins`  (
  `id` int NOT NULL AUTO_INCREMENT,
  `username` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '用户名',
  `password` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '密码',
  `email` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '邮箱',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `last_login` timestamp NULL DEFAULT NULL COMMENT '最后登录时间',
  `status` tinyint(1) NOT NULL DEFAULT 1 COMMENT '状态:0=禁用,1=启用',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `username`(`username` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 2 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '管理员表' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of admins
-- ----------------------------
INSERT INTO `admins` VALUES (1, 'admin', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'admin@example.com', '2025-08-19 14:32:18', NULL, 1);

-- ----------------------------
-- Table structure for ip_rules
-- ----------------------------
DROP TABLE IF EXISTS `ip_rules`;
CREATE TABLE `ip_rules`  (
  `id` int NOT NULL AUTO_INCREMENT,
  `ip` varchar(45) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '单个IP',
  `ip_range` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT 'IP段',
  `type` enum('whitelist','blacklist') CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '类型:whitelist=白名单,blacklist=黑名单',
  `remark` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT '' COMMENT '备注',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `status` tinyint(1) NOT NULL DEFAULT 1 COMMENT '状态:0=禁用,1=启用',
  PRIMARY KEY (`id`) USING BTREE,
  INDEX `type`(`type` ASC) USING BTREE,
  INDEX `status`(`status` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 7 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = 'IP规则表' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of ip_rules
-- ----------------------------
INSERT INTO `ip_rules` VALUES (1, '127.0.0.1', '', 'whitelist', '', '2025-08-19 15:44:45', 1);
INSERT INTO `ip_rules` VALUES (2, '::1', '', 'whitelist', '', '2025-08-19 15:58:07', 1);
INSERT INTO `ip_rules` VALUES (3, '', '66.249.80.1-66.249.80.255', 'blacklist', '', '2025-08-19 16:08:22', 1);
INSERT INTO `ip_rules` VALUES (4, '', '66.249.83.1-66.249.83.255', 'blacklist', '', '2025-08-19 16:08:34', 1);
INSERT INTO `ip_rules` VALUES (5, '', '66.249.88.1-66.249.88.255', 'blacklist', '', '2025-08-19 16:08:42', 1);

-- ----------------------------
-- Table structure for short_links
-- ----------------------------
DROP TABLE IF EXISTS `short_links`;
CREATE TABLE `short_links`  (
  `id` int NOT NULL AUTO_INCREMENT,
  `title` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '链接标题',
  `short_code` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '短链代码',
  `password` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT '' COMMENT '访问密码',
  `original_urls` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '原始URL列表(JSON格式)',
  `fallback_url` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT '' COMMENT '不符合规则后的跳转地址',
  `clicks` int NOT NULL DEFAULT 0 COMMENT '点击次数',
  `remark` varchar(500) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT '' COMMENT '备注',
  `expire_time` timestamp NULL DEFAULT NULL COMMENT '过期时间',
  `create_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `update_time` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `weigh` int NOT NULL DEFAULT 0 COMMENT '权重',
  `status` tinyint(1) NOT NULL DEFAULT 1 COMMENT '状态:0=禁用,1=启用',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `short_code`(`short_code` ASC) USING BTREE,
  INDEX `status`(`status` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 4 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '短链表' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of short_links
-- ----------------------------
INSERT INTO `short_links` VALUES (2, '代理', '1rtt2', '', '[\"http://proxy001.com/index/user/index\",\"https://www.naproxy.com/zh/login/\"]', '', 2, '', NULL, '2025-08-19 16:35:37', '2025-08-19 17:35:28', 0, 1);
INSERT INTO `short_links` VALUES (3, 'ai', 'r2tnn', '', '[\"https://chat8.aichatos.xyz/#/chat/1745834512247\",\"https://chat.deepseek.com/\"]', '', 1, '', NULL, '2025-08-19 17:58:20', '2025-08-19 18:10:01', 0, 1);

-- ----------------------------
-- Table structure for sys_server_ipregkey
-- ----------------------------
DROP TABLE IF EXISTS `sys_server_ipregkey`;
CREATE TABLE `sys_server_ipregkey`  (
  `id` int NOT NULL AUTO_INCREMENT COMMENT 'ID',
  `key` varchar(255) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT 'apikey',
  `status` varchar(55) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '状态',
  `credits` varchar(55) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '剩余积分',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `apikey`(`key` ASC) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1349 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci COMMENT = '防红api' ROW_FORMAT = DYNAMIC;

-- ----------------------------
-- Records of sys_server_ipregkey
-- ----------------------------
INSERT INTO `sys_server_ipregkey` VALUES (1347, 'ira_l2vCEs5ueYBQGue0r8e72Y4N2DMCC81U6Xg3', '0', '0');

SET FOREIGN_KEY_CHECKS = 1;
