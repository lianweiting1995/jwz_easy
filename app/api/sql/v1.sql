/*
 Navicat Premium Data Transfer

 Source Server         : prod
 Source Server Type    : MySQL
 Source Server Version : 80200 (8.2.0)
 Source Host           : 10.0.1.242:3306
 Source Schema         : e_jwz_dev

 Target Server Type    : MySQL
 Target Server Version : 80200 (8.2.0)
 File Encoding         : 65001

 Date: 29/04/2024 21:41:36
*/

SET NAMES utf8mb4;
SET
FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for ad
-- ----------------------------
DROP TABLE IF EXISTS `ad`;
CREATE TABLE `ad`
(
    `id`         int unsigned NOT NULL AUTO_INCREMENT,
    `title`      varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '',
    `link`       varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '跳转链接',
    `cover`      varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '封面',
    `type`       tinyint                                                       NOT NULL DEFAULT '0' COMMENT '类型：1=首页滚动,2=详情,3=内容,4=弹窗',
    `rule`       json                                                                   DEFAULT NULL COMMENT '广告规则',
    `tags`       json                                                                   DEFAULT NULL COMMENT '广告标签',
    `expire_at`  timestamp NULL DEFAULT NULL COMMENT '有效时长',
    `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` timestamp NULL DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
    `deleted_at` timestamp NULL DEFAULT NULL,
    PRIMARY KEY (`id`) USING BTREE,
    KEY          `deleted_at` (`deleted_at`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='广告';

-- ----------------------------
-- Table structure for ad_analysis
-- ----------------------------
DROP TABLE IF EXISTS `ad_analysis`;
CREATE TABLE `ad_analysis`
(
    `id`         int unsigned NOT NULL AUTO_INCREMENT,
    `ad_id`      int unsigned NOT NULL DEFAULT '0' COMMENT 'ad.id',
    `ip`         varchar(15) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci  NOT NULL DEFAULT '0.0.0.0' COMMENT '浏览IP',
    `country`    varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '国家',
    `pv`         int unsigned NOT NULL DEFAULT '0' COMMENT '点击率',
    `date`       char(10) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci     NOT NULL DEFAULT '' COMMENT '日期',
    `hour`       char(2) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci      NOT NULL DEFAULT '' COMMENT '时',
    `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` timestamp NULL DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
    `deleted_at` timestamp NULL DEFAULT NULL,
    PRIMARY KEY (`id`) USING BTREE,
    KEY          `deleted_at` (`deleted_at`) USING BTREE,
    KEY          `ad_id` (`ad_id`) USING BTREE,
    KEY          `date` (`date`,`hour`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='广告统计';

-- ----------------------------
-- Table structure for ad_user_log
-- ----------------------------
DROP TABLE IF EXISTS `ad_user_log`;
CREATE TABLE `ad_user_log`
(
    `id`         int unsigned NOT NULL AUTO_INCREMENT,
    `ad_id`      int unsigned NOT NULL DEFAULT '0' COMMENT 'ad.id',
    `pv`         int unsigned NOT NULL DEFAULT '0' COMMENT '点击量',
    `uid`        int unsigned NOT NULL DEFAULT '0' COMMENT '用户ID',
    `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` timestamp NULL DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
    `deleted_at` timestamp NULL DEFAULT NULL,
    PRIMARY KEY (`id`) USING BTREE,
    KEY          `deleted_at` (`deleted_at`) USING BTREE,
    KEY          `ad_id` (`ad_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='广告阅读日志';

-- ----------------------------
-- Table structure for author
-- ----------------------------
DROP TABLE IF EXISTS `author`;
CREATE TABLE `author`
(
    `id`               int unsigned NOT NULL AUTO_INCREMENT,
    `name`             varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '名称',
    `last_update_date` timestamp NULL DEFAULT NULL COMMENT '作者最近更新的时间',
    `created_at`       timestamp NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at`       timestamp NULL DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
    `deleted_at`       timestamp NULL DEFAULT NULL,
    PRIMARY KEY (`id`) USING BTREE,
    KEY                `deleted_at` (`deleted_at`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=6017 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='作者';

-- ----------------------------
-- Table structure for book
-- ----------------------------
DROP TABLE IF EXISTS `book`;
CREATE TABLE `book`
(
    `id`              int unsigned NOT NULL AUTO_INCREMENT,
    `author_id`       int unsigned NOT NULL DEFAULT '0' COMMENT 'author.id',
    `collect_book_id` int                                                           NOT NULL DEFAULT '0' COMMENT '采集目标在源站ID',
    `title`           varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '标题',
    `description`     text CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci COMMENT '简介',
    `cover`           varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '封面',
    `is_finish`        tinyint(1) NOT NULL DEFAULT '2' COMMENT '是否完结：1=完结,2=连载中,3=已断更',
    `add_at`          timestamp NULL DEFAULT NULL COMMENT '加入时间',
    `last_update_at`  timestamp NULL DEFAULT NULL COMMENT '书籍的最近更新时间',
    `created_at`      timestamp NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at`      timestamp NULL DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
    `deleted_at`      timestamp NULL DEFAULT NULL,
    PRIMARY KEY (`id`) USING BTREE,
    KEY               `deleted_at` (`deleted_at`) USING BTREE,
    KEY               `title` (`title`) USING BTREE,
    KEY               `author_id` (`author_id`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=7246 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='书籍';

-- ----------------------------
-- Table structure for book_category_relation
-- ----------------------------
DROP TABLE IF EXISTS `book_category_relation`;
CREATE TABLE `book_category_relation`
(
    `id`          int unsigned NOT NULL AUTO_INCREMENT,
    `book_id`     int unsigned NOT NULL DEFAULT '0' COMMENT 'book_id',
    `category_id` int unsigned NOT NULL DEFAULT '0' COMMENT 'category_id',
    PRIMARY KEY (`id`) USING BTREE,
    UNIQUE KEY `book_id` (`book_id`,`category_id`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=7246 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='分类';

-- ----------------------------
-- Table structure for book_log
-- ----------------------------
DROP TABLE IF EXISTS `book_log`;
CREATE TABLE `book_log`
(
    `id`           int unsigned NOT NULL AUTO_INCREMENT,
    `book_id`      int unsigned NOT NULL DEFAULT '0' COMMENT 'book_id',
    `pv`           int unsigned NOT NULL DEFAULT '0' COMMENT '点击率',
    `date`         char(10) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '日期',
    `hour`         char(2) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci  NOT NULL DEFAULT '' COMMENT '时',
    `source`       tinyint(1) DEFAULT NULL COMMENT '来源：1=本站,2=外站',
    `analysis_url` varchar(256) COLLATE utf8mb4_general_ci                   NOT NULL DEFAULT '' COMMENT '统计来源',
    `created_at`   timestamp NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at`   timestamp NULL DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
    `deleted_at`   timestamp NULL DEFAULT NULL,
    PRIMARY KEY (`id`) USING BTREE,
    KEY            `book_id` (`date` DESC,`book_id`,`deleted_at`)
) ENGINE=InnoDB AUTO_INCREMENT=7250 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='书籍浏览记录';

-- ----------------------------
-- Table structure for book_source
-- ----------------------------
DROP TABLE IF EXISTS `book_source`;
CREATE TABLE `book_source`
(
    `id`                int unsigned NOT NULL AUTO_INCREMENT,
    `book_id`           int unsigned NOT NULL DEFAULT '0' COMMENT 'book.id',
    `collect_web_id`    int unsigned NOT NULL DEFAULT '0' COMMENT 'book_collect_web.id',
    `url`               varchar(256) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '跳转链接',
    `chapter_number`    int                                     NOT NULL DEFAULT '0' COMMENT '章节数',
    `last_chapter_name` varchar(256) COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '最后的章节名称',
    `last_update_at`    timestamp NULL DEFAULT NULL COMMENT '最后的更新时间',
    `last_collect_at`   timestamp                               NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '最后的采集时间',
    `created_at`        timestamp NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at`        timestamp NULL DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
    `deleted_at`        timestamp NULL DEFAULT NULL,
    PRIMARY KEY (`id`) USING BTREE,
    KEY                 `deleted_at` (`deleted_at`) USING BTREE,
    KEY                 `book_id` (`book_id`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=94560 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='书籍来源';

-- ----------------------------
-- Table structure for book_tag
-- ----------------------------
DROP TABLE IF EXISTS `book_tag`;
CREATE TABLE `book_tag`
(
    `id`         int unsigned NOT NULL AUTO_INCREMENT,
    `name`       varchar(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '',
    `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` timestamp NULL DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
    `deleted_at` timestamp NULL DEFAULT NULL,
    PRIMARY KEY (`id`) USING BTREE,
    UNIQUE KEY `unique_key_name` (`name`),
    KEY          `deleted_at` (`deleted_at`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=1446 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='书籍标签';

-- ----------------------------
-- Table structure for book_tag_relation
-- ----------------------------
DROP TABLE IF EXISTS `book_tag_relation`;
CREATE TABLE `book_tag_relation`
(
    `id`      int unsigned NOT NULL AUTO_INCREMENT,
    `tag_id`  int unsigned NOT NULL DEFAULT '0' COMMENT 'book_tag.id',
    `book_id` int unsigned NOT NULL DEFAULT '0' COMMENT 'book.id',
    PRIMARY KEY (`id`) USING BTREE,
    UNIQUE KEY `tag_id` (`tag_id`,`book_id`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=945 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='书籍标签关联';

-- ----------------------------
-- Table structure for category
-- ----------------------------
DROP TABLE IF EXISTS `category`;
CREATE TABLE `category`
(
    `id`         int unsigned NOT NULL AUTO_INCREMENT,
    `pid`        int                                                           NOT NULL DEFAULT '0' COMMENT '上级ID',
    `source_id`  int unsigned NOT NULL DEFAULT '0' COMMENT '来源ID',
    `name`       varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
    `icon`       varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '分类图标',
    `number`     int unsigned NOT NULL DEFAULT '0' COMMENT '书籍数量',
    `created_at` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` timestamp NULL DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
    `deleted_at` timestamp NULL DEFAULT NULL,
    PRIMARY KEY (`id`) USING BTREE,
    KEY          `deleted_at` (`deleted_at`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=65 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='分类';

-- ----------------------------
-- Table structure for collect_web
-- ----------------------------
DROP TABLE IF EXISTS `collect_web`;
CREATE TABLE `collect_web`
(
    `id`           int unsigned NOT NULL AUTO_INCREMENT,
    `name`         varchar(256) COLLATE utf8mb4_general_ci                       NOT NULL COMMENT '站址名称',
    `domain`       varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '域名',
    `rule`         json                                                                   DEFAULT NULL COMMENT '采集规则',
    `custom_rules` json                                                                   DEFAULT NULL COMMENT '自定义规则',
    `status`       tinyint                                                                DEFAULT '1' COMMENT '站点状态：1=正常使用,2=已停用,',
    `is_use_proxy` int                                                           NOT NULL DEFAULT '1' COMMENT '是否使用代理：1=使用,2=不使用',
    `created_at`   timestamp NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at`   timestamp NULL DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
    `deleted_at`   timestamp NULL DEFAULT NULL,
    PRIMARY KEY (`id`) USING BTREE,
    KEY            `deleted_at` (`deleted_at`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=72 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='采集站点';

-- ----------------------------
-- Table structure for pitted_from
-- ----------------------------
DROP TABLE IF EXISTS `pitted_from`;
CREATE TABLE `pitted_from`
(
    `id`     int unsigned NOT NULL AUTO_INCREMENT COMMENT 'ID',
    `info`   json             DEFAULT NULL COMMENT '附属信息',
    `source` tinyint NOT NULL DEFAULT '0' COMMENT '来源：1=百度,2=bing,3=google',
    PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='进站来源';

-- ----------------------------
-- Table structure for source_log
-- ----------------------------
DROP TABLE IF EXISTS `source_log`;
CREATE TABLE `source_log`
(
    `id`             int unsigned NOT NULL AUTO_INCREMENT,
    `book_id`        int unsigned NOT NULL DEFAULT '0' COMMENT 'book_id',
    `source_id`      int unsigned NOT NULL DEFAULT '0' COMMENT 'book_source.id',
    `collect_number` int unsigned NOT NULL DEFAULT '0' COMMENT '采集数量',
    `date`           char(10) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '日期',
    PRIMARY KEY (`id`) USING BTREE,
    KEY              `source_id` (`source_id`) USING BTREE,
    KEY              `date` (`date`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='采集站的使用记录';

-- ----------------------------
-- Table structure for user
-- ----------------------------
DROP TABLE IF EXISTS `user`;
CREATE TABLE `user`
(
    `id`              int unsigned NOT NULL AUTO_INCREMENT,
    `uuid`            varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '唯一ID',
    `source`          int unsigned NOT NULL DEFAULT '0' COMMENT '来源',
    `nickname`        varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '昵称',
    `account`         varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT '账号',
    `password`        varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '',
    `email`           varchar(256) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '' COMMENT 'Email',
    `type`            tinyint unsigned NOT NULL DEFAULT '1' COMMENT '用户类型：1=游客，2=注册用户',
    `last_login_ip`   varchar(15) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci  NOT NULL DEFAULT '',
    `last_login_date` timestamp NULL DEFAULT NULL COMMENT '上次登录IP',
    `created_at`      timestamp NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at`      timestamp NULL DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
    `deleted_at`      timestamp NULL DEFAULT NULL,
    PRIMARY KEY (`id`) USING BTREE,
    UNIQUE KEY `uuid` (`uuid`) USING BTREE,
    KEY               `account` (`account`) USING BTREE,
    KEY               `deleted_at` (`deleted_at`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='用户';

-- ----------------------------
-- Table structure for user_map
-- ----------------------------
DROP TABLE IF EXISTS `user_map`;
CREATE TABLE `user_map`
(
    `ip`   varchar(15) COLLATE utf8mb4_general_ci NOT NULL COMMENT '用户IP',
    `uid`  int unsigned NOT NULL DEFAULT '0' COMMENT '用户ID，匿名用户为0',
    `date` char(10) COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '统计日期',
    KEY    `date` (`date`,`ip`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='用户地图';

-- ----------------------------
-- Table structure for user_read_history
-- ----------------------------
DROP TABLE IF EXISTS `user_read_history`;
CREATE TABLE `user_read_history`
(
    `id`                 int unsigned NOT NULL AUTO_INCREMENT,
    `user_id`            int unsigned NOT NULL DEFAULT '0' COMMENT 'user.id',
    `book_id`            int unsigned NOT NULL DEFAULT '0' COMMENT 'book_id',
    `source_id`          int unsigned NOT NULL DEFAULT '0' COMMENT 'book_source.id',
    `read_url`           varchar(256) COLLATE utf8mb4_general_ci NOT NULL COMMENT '阅读的采集站的链接',
    `read_chapter_index` int unsigned NOT NULL DEFAULT '0' COMMENT '阅读的章节位置',
    `created_at`         timestamp NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at`         timestamp NULL DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
    `deleted_at`         timestamp NULL DEFAULT NULL,
    PRIMARY KEY (`id`) USING BTREE,
    KEY                  `user_id` (`user_id`,`deleted_at`) USING BTREE,
    KEY                  `book_id` (`book_id`,`deleted_at`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='历史记录';

SET
FOREIGN_KEY_CHECKS = 1;
