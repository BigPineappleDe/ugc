create table ugc_answer_votes
(
    id         bigint auto_increment
        primary key,
    answer_id  bigint  not null comment '回答ID',
    user_id    bigint  not null comment '用户ID',
    vote_type  tinyint not null comment '投票类型：1-赞同, -1-反对',
    created_at int     not null,
    constraint uk_answer_user
        unique (answer_id, user_id, vote_type)
)
    comment '回答投票记录表' charset = utf8mb4;

create table ugc_answers
(
    answer_id        bigint auto_increment comment '回答ID'
        primary key,
    question_id      bigint               not null comment '关联的问题ID',
    parent_answer_id bigint     default 0 not null comment '主回答ID；0-表示回答的最顶层',
    child_count      int        default 0 null comment '子回复数量',
    content          longtext             not null comment '回答内容',
    author_id        bigint unsigned      not null comment '答复者ID',
    reply_by         bigint     default 0 not null comment '回复人',
    created_at       int                  not null comment '创建时间',
    updated_at       int                  not null comment '最后更新时间',
    upvote_count     int        default 0 null comment '赞同数',
    downvote_count   int        default 0 null comment '反对数',
    status           tinyint(1) default 0 null comment '回答状态：0-审核中；1-正常',
    deleted          tinyint(1) default 0 null comment '删除：0-未删除；1-已删除',
    deleted_at       int        default 0 null comment '删除时间'
)
    comment '回答表' charset = utf8mb4;

create index idx_author_id
    on ugc_answers (author_id);

create index ugc_answers_question_id_parent_answer_id_author_id_index
    on ugc_answers (question_id, parent_answer_id, author_id);

create table ugc_categories
(
    category_id   bigint auto_increment comment '类别ID'
        primary key,
    category_name varchar(100)          not null comment '类别名称，如：编程、数据库',
    category_desc varchar(300)          null comment '类别描述',
    is_display    tinyint(1) default 1  not null comment '是否显示：0-否；1-是',
    sort          tinyint    default 99 not null comment '排序，越小越靠前',
    deleted       tinyint(1) default 0  not null comment '删除状态：0-否；1-已删除',
    deleted_at    int                   null comment '删除时间',
    created_at    int                   not null,
    updated_at    int                   not null comment '更新时间',
    constraint category_name
        unique (category_name),
    constraint uk_name
        unique (category_name)
)
    comment '问题类别表' charset = utf8mb4;

create table ugc_contacts
(
    id           bigint auto_increment
        primary key,
    user_id      bigint       not null comment '拥有者',
    contact_id   bigint       not null comment '联系人',
    nickname     varchar(200) null comment '备注名',
    created_at   int          not null comment '添加时间',
    last_chat_at int          null comment '最近一次聊天时间'
)
    comment '用户通讯录信息表';

create index ugc_contacts_user_id_index
    on ugc_contacts (user_id);

create table ugc_feedback
(
    id         bigint auto_increment
        primary key,
    user_id    bigint               not null comment '反馈人',
    content    text                 not null comment '反馈内容',
    status     tinyint(1) default 0 not null comment '处理状态：0-未处理；1-已处理',
    created_at int                  not null comment '提交时间',
    updated_at int                  not null comment '更新时间'
)
    comment '反馈业务';

create table ugc_file
(
    file_id    bigint auto_increment comment '文件ID'
        primary key,
    file_name  varchar(255)             null comment '文件名',
    file_type  char(10) default 'local' not null comment '文件类型：local-本地',
    file_path  varchar(512)             null comment '文件路径',
    mime_type  varchar(100)             null comment '文件的MIME类型，如image/jpeg',
    file_size  bigint   default 0       not null comment '文件大小，单位：字节',
    file_hash  varchar(64)              not null comment '文件hash，用于校验和去重',
    created_by int                      null comment '创建人',
    created_at int                      null comment '更新时间',
    constraint ugc_file_pk_2
        unique (file_hash)
)
    comment '文件表';

create table ugc_messages
(
    id           bigint               not null
        primary key,
    sender_id    bigint               not null comment '发送者',
    recipient_id bigint               not null comment '接收者',
    content      text                 not null comment '聊天内容',
    status       tinyint(1) default 0 not null comment '已读状态：0-未读；1-已读',
    created_at   int                  not null comment '发送时间',
    updated_at   int                  not null comment '更新时间'
)
    comment '聊天消息表';

create index ugc_messages_sender_id_recipient_id_status_index
    on ugc_messages (sender_id, recipient_id, status);

create table ugc_question_categories
(
    id          bigint auto_increment
        primary key,
    question_id bigint not null comment '问题ID',
    category_id bigint not null comment '类别ID',
    constraint uk_question_category
        unique (question_id, category_id)
)
    comment '问题与类别关联表' charset = utf8mb4;

create index idx_category_id
    on ugc_question_categories (category_id);

create table ugc_question_collection
(
    id          bigint auto_increment
        primary key,
    question_id bigint null comment '话题ID',
    user_id     bigint null comment '收藏人',
    created_at  int    null comment '收藏时间',
    constraint ugc_question_collection_user_id_question_id_uindex
        unique (user_id, question_id)
)
    comment '问题收藏信息表';

create table ugc_question_follows
(
    id          bigint auto_increment
        primary key,
    user_id     bigint not null comment '关注者用户ID',
    question_id bigint not null comment '被关注的问题ID',
    created_at  int    not null,
    constraint uk_user_question
        unique (user_id, question_id)
)
    comment '问题关注表' charset = utf8mb4;

create table ugc_question_like
(
    id          bigint auto_increment
        primary key,
    question_id bigint null comment '话题ID',
    user_id     bigint null comment '点赞人',
    created_at  int    null comment '点赞时间',
    constraint ugc_question_like_user_id_question_id_uindex
        unique (user_id, question_id)
)
    comment '问题点赞信息表';

create table ugc_question_tags
(
    id          bigint auto_increment
        primary key,
    question_id bigint not null comment '问题ID',
    tag_id      bigint not null comment '标签ID',
    constraint uk_question_tag
        unique (question_id, tag_id)
)
    comment '问题标签关联表' charset = utf8mb4;

create table ugc_questions
(
    question_id  bigint auto_increment comment '问题ID'
        primary key,
    title        varchar(255)         not null comment '问题标题',
    content      text                 not null comment '问题内容',
    author_id    bigint               not null comment '提问者ID',
    answer_count int        default 0 null comment '回答数量',
    like_count   int        default 0 null comment '喜欢数量',
    view_count   int        default 0 null comment '浏览量',
    recommend    tinyint(1) default 0 not null comment '是否推荐：0-否；1-是',
    status       tinyint(1) default 0 not null comment '状态：0-审核中；1-正常',
    draft        tinyint(1) default 0 not null comment '草稿：0-否；1-是',
    deleted      tinyint(1) default 0 not null comment '删除状态：0-未删除；1-已删除',
    deleted_at   int        default 0 null comment '删除时间',
    created_at   int                  not null,
    updated_at   int                  not null
)
    comment '问题表';

create table ugc_subscribe_user
(
    id         bigint auto_increment
        primary key,
    subscriber bigint not null comment '订阅人',
    subscribed bigint not null comment '被订阅人',
    created_at int    null comment '订阅时间',
    constraint ugc_subscribe_user_pk_2
        unique (subscriber, subscribed)
)
    comment '订阅用户表';

create index ugc_subscribe_user_pk_3
    on ugc_subscribe_user (subscribed, subscriber);

create table ugc_sys_cfg
(
    cfg_id      int auto_increment comment '配置ID'
        primary key,
    cfg_key     varchar(30)  not null comment '配置标记',
    cfg_value   varchar(255) not null comment '配置值',
    cfg_comment varchar(200) not null comment '配置说明',
    created_at  datetime     null comment '创建时间',
    updated_at  datetime     null comment '更新时间',
    created_by  int          null comment '创建人',
    updated_by  int          null comment '更新人',
    constraint ugc_sys_cfg_pk_2
        unique (cfg_key)
)
    comment '系统配置信息表';

create table ugc_tag_subscribe
(
    id         bigint auto_increment
        primary key,
    user_id    bigint not null comment '订阅用户',
    tag_id     bigint not null comment '话题ID',
    created_at int    not null comment '订阅时间',
    constraint ugc_tag_subscribe_user_id_tag_id_uindex
        unique (user_id, tag_id)
)
    comment '话题订阅表';

create table ugc_tags
(
    tag_id      bigint auto_increment
        primary key,
    tag_name    varchar(200) not null comment '标签名',
    tag_title   varchar(200) null,
    tag_content text         null,
    tag_banner  varchar(64)  null comment '图片，file表的hash值',
    created_by  bigint       not null comment '添加用户',
    created_at  int          not null comment '增加时间',
    constraint ugc_tags_pk_2
        unique (tag_name)
)
    comment '标签库';

create table ugc_user
(
    user_id         bigint auto_increment comment '用户唯一ID'
        primary key,
    account         varchar(200)         not null comment '账号',
    username        varchar(200)         not null comment '用户名',
    role            tinyint(1) default 0 not null comment '角色：0-普通用户；1-管理员',
    email           varchar(200)         not null comment '邮箱',
    password_hash   varchar(200)         not null comment '密码',
    salt            varchar(10)          not null comment '盐值，与密码参与计算',
    status          tinyint(1) default 1 not null comment '状态：0-关闭；1-正常',
    created_at      int                  not null comment '注册时间戳',
    last_login_at   int                  not null comment '最后一次登录的时间戳',
    biography       varchar(1000)        null comment '个人简介',
    avatar_url      varchar(64)          null comment '头像地址：file表的hash值',
    verified_status tinyint(1) default 0 not null comment '验证状态：0-未验证；1-已验证',
    constraint ugc_user_pk
        unique (email)
)
    comment '用户表';

create index ugc_user_email_status_verified_status_index
    on ugc_user (email, status, verified_status);
