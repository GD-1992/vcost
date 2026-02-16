CREATE TABLE `sys_user`
(
    `id`                 bigint      NOT NULL AUTO_INCREMENT COMMENT '用户ID',
    `username`           varchar(50) NOT NULL COMMENT '用户名/手机号',
    `password`           varchar(100)         DEFAULT NULL COMMENT '加密密码（支持免密登录则可为空）',
    `nickname`           varchar(50)          DEFAULT NULL COMMENT '用户昵称',
    `avatar`             varchar(255)         DEFAULT NULL COMMENT '头像URL',
    `email`              varchar(100)         DEFAULT NULL COMMENT '邮箱',
    `phone`              varchar(20)          DEFAULT NULL COMMENT '手机号',
    `member_type`        tinyint     NOT NULL DEFAULT 0 COMMENT '会员类型 0-免费 1-月度会员 2-年度会员 3-终身会员',
    `member_expire_time` datetime             DEFAULT NULL COMMENT '会员过期时间（终身会员为9999-12-31）',
    `status`             tinyint     NOT NULL DEFAULT 1 COMMENT '状态 0-禁用 1-正常',
    `last_login_time`    datetime             DEFAULT NULL COMMENT '最后登录时间',
    `deleted`            tinyint     NOT NULL DEFAULT 0 COMMENT '软删除 0-未删 1-已删',
    `create_time`        datetime    NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `update_time`        datetime    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_username` (`username`),
    KEY                  `idx_member` (`member_type`,`member_expire_time`),
    KEY                  `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统用户表';

CREATE TABLE `biz_ledger`
(
    `id`              bigint      NOT NULL AUTO_INCREMENT COMMENT '账本ID',
    `ledger_name`     varchar(50) NOT NULL COMMENT '账本名称（如：日常记账、旅行账本）',
    `owner_id`        bigint      NOT NULL COMMENT '账本创建人ID（关联sys_user.id）',
    `description`     varchar(255)         DEFAULT NULL COMMENT '账本描述',
    `currency`        varchar(10) NOT NULL DEFAULT 'CNY' COMMENT '默认币种（如：CNY/USD/EUR）',
    `month_start_day` tinyint     NOT NULL DEFAULT 1 COMMENT '月度起始日（1-28）',
    `is_default`      tinyint     NOT NULL DEFAULT 0 COMMENT '是否默认账本 0-否 1-是',
    `ext_json`        json                 DEFAULT NULL COMMENT '扩展配置（如：账本主题、显示规则）',
    `deleted`         tinyint     NOT NULL DEFAULT 0 COMMENT '软删除 0-未删 1-已删',
    `create_time`     datetime    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `update_time`     datetime    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY               `idx_owner` (`owner_id`),
    KEY               `idx_default` (`owner_id`,`is_default`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='账本表';

CREATE TABLE `biz_ledger_share`
(
    `id`          bigint   NOT NULL AUTO_INCREMENT COMMENT '共享ID',
    `ledger_id`   bigint   NOT NULL COMMENT '账本ID（关联biz_ledger.id）',
    `user_id`     bigint   NOT NULL COMMENT '被共享用户ID（关联sys_user.id）',
    `permission`  tinyint  NOT NULL DEFAULT 1 COMMENT '权限 1-只读 2-可编辑 3-管理员',
    `status`      tinyint  NOT NULL DEFAULT 1 COMMENT '状态 0-已拒绝 1-有效 2-已过期',
    `expire_time` datetime          DEFAULT NULL COMMENT '共享过期时间（永久则为NULL）',
    `deleted`     tinyint  NOT NULL DEFAULT 0,
    `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `update_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_ledger_user` (`ledger_id`,`user_id`),
    KEY           `idx_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='账本共享表';

CREATE TABLE `biz_category`
(
    `id`            bigint      NOT NULL AUTO_INCREMENT COMMENT '分类ID',
    `user_id`       bigint      NOT NULL COMMENT '用户ID（关联sys_user.id）',
    `ledger_id`     bigint               DEFAULT NULL COMMENT '账本ID（NULL表示全局分类）',
    `category_name` varchar(50) NOT NULL COMMENT '分类名称',
    `category_type` tinyint     NOT NULL COMMENT '分类类型 1-收入 2-支出 3-转账',
    `icon`          varchar(50)          DEFAULT NULL COMMENT '图标标识（如：ic_food）',
    `color`         varchar(20)          DEFAULT '#666666' COMMENT '颜色值',
    `sort`          int         NOT NULL DEFAULT 0 COMMENT '排序（升序）',
    `is_system`     tinyint     NOT NULL DEFAULT 0 COMMENT '是否系统默认分类 0-自定义 1-系统',
    `deleted`       tinyint     NOT NULL DEFAULT 0,
    `create_time`   datetime    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `update_time`   datetime    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_user_ledger_name` (`user_id`,`ledger_id`,`category_name`,`category_type`),
    KEY             `idx_user_type` (`user_id`,`category_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='收支分类表';

CREATE TABLE `biz_tag`
(
    `id`          bigint      NOT NULL AUTO_INCREMENT COMMENT '标签ID',
    `user_id`     bigint      NOT NULL COMMENT '用户ID',
    `ledger_id`   bigint               DEFAULT NULL COMMENT '账本ID（NULL表示全局标签）',
    `tag_name`    varchar(30) NOT NULL COMMENT '标签名称',
    `color`       varchar(20)          DEFAULT '#999999' COMMENT '标签颜色',
    `deleted`     tinyint     NOT NULL DEFAULT 0,
    `create_time` datetime    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `update_time` datetime    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_user_ledger_name` (`user_id`,`ledger_id`,`tag_name`),
    KEY           `idx_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='标签表';

CREATE TABLE `biz_account`
(
    `id`           bigint         NOT NULL AUTO_INCREMENT COMMENT '账户ID',
    `user_id`      bigint         NOT NULL COMMENT '用户ID',
    `account_name` varchar(50)    NOT NULL COMMENT '账户名称（如：招商银行储蓄卡）',
    `account_type` tinyint        NOT NULL COMMENT '账户类型 1-现金 2-储蓄卡 3-信用卡 4-支付宝 5-微信 6-储值卡 7-其他',
    `currency`     varchar(10)    NOT NULL DEFAULT 'CNY' COMMENT '币种',
    `balance`      decimal(16, 2) NOT NULL DEFAULT 0.00 COMMENT '账户余额',
    `credit_limit` decimal(16, 2)          DEFAULT 0.00 COMMENT '信用卡额度（仅信用卡类型有效）',
    `remark`       varchar(255)            DEFAULT NULL COMMENT '备注',
    `sort`         int            NOT NULL DEFAULT 0 COMMENT '排序',
    `deleted`      tinyint        NOT NULL DEFAULT 0,
    `create_time`  datetime       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `update_time`  datetime       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY            `idx_user` (`user_id`),
    KEY            `idx_type` (`user_id`,`account_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='资产账户表';

CREATE TABLE `biz_bill`
(
    `id`                bigint         NOT NULL AUTO_INCREMENT COMMENT '账单ID',
    `user_id`           bigint         NOT NULL COMMENT '用户ID',
    `ledger_id`         bigint         NOT NULL COMMENT '账本ID',
    `bill_type`         tinyint        NOT NULL COMMENT '账单类型 1-收入 2-支出 3-转账 4-债务 5-报销 6-退款 7-手续费 8-优惠券',
    `category_id`       bigint         NOT NULL COMMENT '分类ID（关联biz_category.id）',
    `account_id`        bigint         NOT NULL COMMENT '账户ID（支出/收入：对应收支账户；转账：对应转出账户）',
    `target_account_id` bigint                  DEFAULT NULL COMMENT '目标账户ID（仅转账/还款类型有效）',
    `amount`            decimal(16, 2) NOT NULL COMMENT '金额（支出为正，收入为正，转账为转出金额）',
    `currency`          varchar(10)    NOT NULL DEFAULT 'CNY' COMMENT '币种',
    `bill_time`         datetime       NOT NULL COMMENT '记账时间（精确到分钟）',
    `remark`            varchar(500)            DEFAULT NULL COMMENT '备注',
    `bill_img`          varchar(255)            DEFAULT NULL COMMENT '账单图片URL（会员功能）',
    `is_cycle`          tinyint        NOT NULL DEFAULT 0 COMMENT '是否周期账单 0-否 1-是',
    `cycle_id`          bigint                  DEFAULT NULL COMMENT '关联周期账单ID（biz_cycle_bill.id）',
    `is_installment`    tinyint        NOT NULL DEFAULT 0 COMMENT '是否分期 0-否 1-是',
    `installment_id`    bigint                  DEFAULT NULL COMMENT '关联分期账单ID（biz_installment.id）',
    `deleted`           tinyint        NOT NULL DEFAULT 0,
    `create_time`       datetime       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `update_time`       datetime       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY                 `idx_user_ledger` (`user_id`,`ledger_id`),
    KEY                 `idx_bill_time` (`user_id`,`bill_time`),
    KEY                 `idx_category` (`user_id`,`category_id`),
    KEY                 `idx_account` (`user_id`,`account_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='账单主表';

CREATE TABLE `biz_bill_tag`
(
    `id`          bigint   NOT NULL AUTO_INCREMENT COMMENT '关联ID',
    `bill_id`     bigint   NOT NULL COMMENT '账单ID',
    `tag_id`      bigint   NOT NULL COMMENT '标签ID',
    `deleted`     tinyint  NOT NULL DEFAULT 0,
    `create_time` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_bill_tag` (`bill_id`,`tag_id`),
    KEY           `idx_tag` (`tag_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='账单标签关联表';

CREATE TABLE `biz_cycle_bill`
(
    `id`                bigint         NOT NULL AUTO_INCREMENT COMMENT '周期账单ID',
    `user_id`           bigint         NOT NULL COMMENT '用户ID',
    `ledger_id`         bigint         NOT NULL COMMENT '账本ID',
    `bill_type`         tinyint        NOT NULL COMMENT '账单类型（同biz_bill.bill_type）',
    `category_id`       bigint         NOT NULL COMMENT '分类ID',
    `account_id`        bigint         NOT NULL COMMENT '账户ID',
    `target_account_id` bigint                  DEFAULT NULL COMMENT '目标账户ID（仅转账有效）',
    `amount`            decimal(16, 2) NOT NULL COMMENT '金额',
    `cycle_type`        tinyint        NOT NULL COMMENT '周期类型 1-每日 2-每周 3-每月 4-每年 5-自定义间隔',
    `cycle_interval`    int            NOT NULL DEFAULT 1 COMMENT '周期间隔（如：每2周则为2）',
    `start_time`        datetime       NOT NULL COMMENT '开始时间',
    `end_time`          datetime                DEFAULT NULL COMMENT '结束时间（永久则为NULL）',
    `execute_day`       varchar(50)             DEFAULT NULL COMMENT '执行日（每月：1,15；每周：1,3 代表周一/周三）',
    `status`            tinyint        NOT NULL DEFAULT 1 COMMENT '状态 0-暂停 1-运行中',
    `remark`            varchar(500)            DEFAULT NULL COMMENT '备注',
    `deleted`           tinyint        NOT NULL DEFAULT 0,
    `create_time`       datetime       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `update_time`       datetime       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY                 `idx_user` (`user_id`),
    KEY                 `idx_status` (`user_id`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='周期账单表';

CREATE TABLE `biz_installment`
(
    `id`               bigint         NOT NULL AUTO_INCREMENT COMMENT '分期ID',
    `user_id`          bigint         NOT NULL COMMENT '用户ID',
    `ledger_id`        bigint         NOT NULL COMMENT '账本ID',
    `installment_name` varchar(50)    NOT NULL COMMENT '分期名称（如：手机分期）',
    `total_amount`     decimal(16, 2) NOT NULL COMMENT '分期总金额',
    `total_period`     int            NOT NULL COMMENT '总期数',
    `current_period`   int            NOT NULL DEFAULT 0 COMMENT '已还期数',
    `period_amount`    decimal(16, 2) NOT NULL COMMENT '每期金额',
    `start_time`       datetime       NOT NULL COMMENT '开始时间',
    `pay_account_id`   bigint         NOT NULL COMMENT '还款账户ID',
    `status`           tinyint        NOT NULL DEFAULT 1 COMMENT '状态 0-已结束 1-还款中 2-暂停',
    `deleted`          tinyint        NOT NULL DEFAULT 0,
    `create_time`      datetime       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `update_time`      datetime       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY                `idx_user` (`user_id`),
    KEY                `idx_status` (`user_id`,`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='分期账单表';

CREATE TABLE `biz_budget`
(
    `id`            bigint         NOT NULL AUTO_INCREMENT COMMENT '预算ID',
    `user_id`       bigint         NOT NULL COMMENT '用户ID',
    `ledger_id`     bigint         NOT NULL COMMENT '账本ID',
    `budget_type`   tinyint        NOT NULL COMMENT '预算类型 1-总预算 2-分类预算',
    `category_id`   bigint                  DEFAULT NULL COMMENT '分类ID（仅分类预算有效）',
    `cycle_type`    tinyint        NOT NULL COMMENT '周期类型 1-月度 2-年度',
    `budget_amount` decimal(16, 2) NOT NULL COMMENT '预算金额',
    `year`          int            NOT NULL COMMENT '年份（如：2026）',
    `month`         tinyint                 DEFAULT NULL COMMENT '月份（仅月度预算有效，1-12）',
    `used_amount`   decimal(16, 2) NOT NULL DEFAULT 0.00 COMMENT '已使用金额',
    `deleted`       tinyint        NOT NULL DEFAULT 0,
    `create_time`   datetime       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `update_time`   datetime       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_user_ledger_type` (`user_id`,`ledger_id`,`budget_type`,`category_id`,`year`,`month`),
    KEY             `idx_user_year` (`user_id`,`year`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='预算表';

CREATE TABLE `sys_backup`
(
    `id`          bigint       NOT NULL AUTO_INCREMENT COMMENT '备份ID',
    `user_id`     bigint       NOT NULL COMMENT '用户ID',
    `backup_type` tinyint      NOT NULL COMMENT '备份类型 1-手动备份 2-自动备份 3-数据导出',
    `backup_url`  varchar(255) NOT NULL COMMENT '备份文件URL',
    `backup_size` bigint                DEFAULT NULL COMMENT '备份文件大小（字节）',
    `backup_time` datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '备份时间',
    `expire_time` datetime              DEFAULT NULL COMMENT '过期时间（永久则为NULL）',
    `deleted`     tinyint      NOT NULL DEFAULT 0,
    `create_time` datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY           `idx_user` (`user_id`),
    KEY           `idx_backup_time` (`user_id`,`backup_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='数据备份表';

CREATE TABLE `sys_member_order`
(
    `id`          bigint         NOT NULL AUTO_INCREMENT COMMENT '订单ID',
    `user_id`     bigint         NOT NULL COMMENT '用户ID',
    `order_no`    varchar(50)    NOT NULL COMMENT '订单编号',
    `member_type` tinyint        NOT NULL COMMENT '会员类型（同sys_user.member_type）',
    `amount`      decimal(10, 2) NOT NULL COMMENT '支付金额',
    `pay_type`    tinyint                 DEFAULT NULL COMMENT '支付方式 1-微信 2-支付宝 3-苹果内购',
    `pay_status`  tinyint        NOT NULL DEFAULT 0 COMMENT '支付状态 0-未支付 1-已支付 2-已退款',
    `pay_time`    datetime                DEFAULT NULL COMMENT '支付时间',
    `expire_time` datetime                DEFAULT NULL COMMENT '会员过期时间',
    `deleted`     tinyint        NOT NULL DEFAULT 0,
    `create_time` datetime       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `update_time` datetime       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_order_no` (`order_no`),
    KEY           `idx_user` (`user_id`),
    KEY           `idx_pay_status` (`pay_status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='会员订单表';

-- 添加缺失的表

CREATE TABLE `sys_token_blacklist`
(
    `id`          bigint      NOT NULL AUTO_INCREMENT COMMENT 'ID',
    `token`       varchar(500) NOT NULL COMMENT '令牌值',
    `expire_time` datetime    NOT NULL COMMENT '过期时间',
    `create_time` datetime    NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    KEY           `idx_token` (`token`),
    KEY           `idx_expire` (`expire_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='令牌黑名单表';

CREATE TABLE `biz_bill_split`
(
    `id`          bigint         NOT NULL AUTO_INCREMENT COMMENT '拆分ID',
    `bill_id`     bigint         NOT NULL COMMENT '账单ID（关联biz_bill.id）',
    `category_id` bigint         NOT NULL COMMENT '分类ID（关联biz_category.id）',
    `amount`      decimal(16, 2) NOT NULL COMMENT '拆分金额',
    `percentage`  decimal(5, 2)  NOT NULL COMMENT '拆分比例',
    `remark`      varchar(255)            DEFAULT NULL COMMENT '备注',
    `create_time` datetime       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_bill_category` (`bill_id`,`category_id`),
    KEY           `idx_bill` (`bill_id`),
    KEY           `idx_category` (`category_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='账单拆分表';

CREATE TABLE `sys_notification`
(
    `id`          bigint       NOT NULL AUTO_INCREMENT COMMENT '通知ID',
    `user_id`     bigint       NOT NULL COMMENT '用户ID',
    `title`       varchar(100) NOT NULL COMMENT '通知标题',
    `content`     text         NOT NULL COMMENT '通知内容',
    `notification_type` tinyint NOT NULL COMMENT '通知类型 1-系统通知 2-账单提醒 3-会员提醒',
    `is_read`     tinyint      NOT NULL DEFAULT 0 COMMENT '是否已读 0-未读 1-已读',
    `expire_time` datetime             DEFAULT NULL COMMENT '过期时间',
    `deleted`     tinyint      NOT NULL DEFAULT 0,
    `create_time` datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`),
    KEY           `idx_user` (`user_id`),
    KEY           `idx_read` (`user_id`,`is_read`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统通知表';

CREATE TABLE `sys_log`
(
    `id`          bigint       NOT NULL AUTO_INCREMENT COMMENT '日志ID',
    `user_id`     bigint                DEFAULT NULL COMMENT '用户ID（NULL表示系统操作）',
    `module`      varchar(50)  NOT NULL COMMENT '操作模块',
    `action`      varchar(100) NOT NULL COMMENT '操作动作',
    `request_ip`  varchar(50)           DEFAULT NULL COMMENT '请求IP',
    `user_agent`  varchar(255)          DEFAULT NULL COMMENT '用户代理',
    `params`      text                  DEFAULT NULL COMMENT '操作参数',
    `result`      text                  DEFAULT NULL COMMENT '操作结果',
    `status`      tinyint      NOT NULL DEFAULT 1 COMMENT '操作状态 0-失败 1-成功',
    `error_msg`   text                  DEFAULT NULL COMMENT '错误信息',
    `create_time` datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`id`),
    KEY           `idx_user` (`user_id`),
    KEY           `idx_module` (`module`),
    KEY           `idx_time` (`create_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统日志表';