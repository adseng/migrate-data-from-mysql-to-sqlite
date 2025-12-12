## 数据库迁移脚本

from mysql to sqlite


### start

```bash

go mod tidy
go run .

```


### mysql to sqlite

```sql



create table bs_db.behavior_record
(
    id          varchar(32) not null comment '主键id'
        primary key,
    test_id     varchar(32) not null comment '测试记录id',
    block_num   int(3)      not null comment '第几个任务段',
    num         int(3)      null comment '题目顺序',
    type        int(2)      not null comment '题目类型 1 目标  2 非目标',
    result      int(2)      not null comment '结果 0 未做答 1 正确 2 错误',
    duration    int(10)     not null comment '作答反应时间 -1 未做答',
    create_time datetime    null comment '创建时间'
)
    comment '病人答题结果记录' charset = utf8mb4;



create table main.t_behavior_record
(
    id          INTEGER not null
        primary key,
    test_id     INTEGER not null,
    block_num   INTEGER not null,
    num         INTEGER,
    type        INTEGER not null,
    result      INTEGER not null,
    duration    INTEGER not null,
    create_time TEXT
);

create table bs_db.brain_area
(
    id           varchar(32)  not null comment '主键id'
        primary key,
    laser_cap_id varchar(32)  not null comment '帽子排布的id',
    name         varchar(20)  not null comment '脑区的名字',
    abbreviation varchar(50)  not null comment '脑区缩写',
    channel      varchar(255) not null comment '通道，用逗号隔开',
    type         varchar(10)  not null comment '脑区类型，区分报告用还是页面展示用(report、show)',
    description  varchar(100) null comment '描述',
    create_time  datetime     not null comment '创建时间',
    update_time  datetime     null comment '更新时间'
)
    comment '帽子排布的各脑区通道' charset = utf8mb4;





create table main.t_brain_area
(
    id           INTEGER not null
        primary key,
    laser_cap_id INTEGER not null,
    name         TEXT    not null,
    abbreviation TEXT    not null,
    channel      TEXT    not null,
    type         TEXT    not null,
    description  TEXT,
    create_time  TEXT    not null,
    update_time  TEXT
);

create table bs_db.category
(
    id        varchar(32)      not null comment 'id'
        primary key,
    type      varchar(50)      null comment '类型',
    name      varchar(100)     not null comment '分类名称',
    parent_id varchar(32)      null comment '父级分类的id',
    level     int(2)           not null comment '分类所处的层级',
    sort      int(3)           null comment '排序',
    is_show   int(2) default 1 not null comment '是否展示 1展示   2不展示'
)
    comment '多级分类表' charset = utf8mb4;


create table main.t_category
(
    id        INTEGER           not null
        primary key,
    type      TEXT,
    name      TEXT              not null,
    parent_id TEXT,
    level     INTEGER           not null,
    sort      INTEGER,
    is_show   INTEGER default 1 not null
);


create table bs_db.config
(
    id                 varchar(32)      not null
        primary key,
    page_sampling_rate int(5)           not null comment '页面显示采样率(默认20)',
    organization       varchar(100)     null comment '机构名称',
    sub_organization   varchar(100)     null comment '机构名称副标题',
    file_path          varchar(100)     null comment '文件保存路径',
    export_path        varchar(200)     null comment '导出文件路径',
    is_save_report     int(2) default 2 null comment '关闭报告时是否保存报告PDF文件 1是 2否',
    stim_freq          float            null comment 'tms刺激频率',
    stim_count         float            null comment '刺激个数',
    stim_time          float            null comment '刺激时间',
    interval_time      float            null comment 'tms间隔时间'
)
    comment '配置表' charset = utf8mb4;



create table main.t_config
(
    id                 INTEGER not null
        primary key,
    page_sampling_rate INTEGER not null,
    organization       TEXT,
    sub_organization   TEXT,
    file_path          TEXT,
    export_path        TEXT,
    is_save_report     INTEGER default 2,
    stim_freq          REAL,
    stim_count         REAL,
    stim_time          REAL,
    interval_time      REAL
);



-- auto-generated definition
create table default_solution
(
    id          varchar(32) not null
        primary key,
    solution_id varchar(32) not null comment '解决方案id',
    order_num   int(2)      not null comment '方案顺序',
    create_time datetime    not null comment '创建时间',
    update_time datetime    null comment '更新时间'
)
    comment '所有病人的默认方案' charset = utf8mb4;

-- auto-generated definition
create table t_default_solution
(
    id          INTEGER not null
        primary key,
    solution_id INTEGER not null,
    order_num   INTEGER not null,
    create_time TEXT    not null,
    update_time TEXT
);




-- auto-generated definition
create table dict
(
    id          varchar(32) not null
        primary key,
    code        varchar(32) not null comment '编码',
    name        varchar(32) not null comment '名称',
    description varchar(64) null comment '描述',
    create_time datetime    not null comment '创建时间',
    update_time datetime    null
)
    comment '数据字典' charset = utf8mb4;

create table t_dict
(
    id          INTEGER not null
        primary key,
    code        TEXT    not null,
    name        TEXT    not null,
    description TEXT,
    create_time TEXT    not null,
    update_time TEXT
);

create table bs_db.dict_item
(
    id          varchar(32) not null
        primary key,
    dict_id     varchar(32) not null comment '字典ID',
    name        varchar(32) not null comment '数据字典选项名称',
    dict_value  int         not null comment '字典值',
    sort        tinyint     not null comment '排序',
    status      int(1)      not null comment '1正常 2冻结',
    create_time datetime    not null comment '创建时间',
    update_time datetime    null comment '修改时间'
)
    comment '字典子项' charset = utf8mb4;

create table main.t_dict_item
(
    id          INTEGER not null
        primary key,
    dict_id     INTEGER not null,
    name        TEXT    not null,
    dict_value  INTEGER not null,
    sort        INTEGER not null,
    status      INTEGER not null,
    create_time TEXT    not null,
    update_time TEXT
);


create table bs_db.go_task
(
    id          varchar(32)      not null comment '主键id'
        primary key,
    image_name  varchar(50)      not null comment '图片的名字,共两个图片,若为nogo,则第一个为go图片,第二个为nogo图片',
    task_type   int(2) default 0 not null comment '图片所属的任务类型,1为go,2为nogo,0为没有选中',
    create_time datetime         not null comment '创建时间',
    update_time datetime         null comment '更新时间'
)
    comment 'go_nogo任务中的图片库' charset = utf8mb4;

create table main.t_go_task
(
    id          INTEGER           not null
        primary key,
    image_name  TEXT              not null,
    task_type   INTEGER default 0 not null,
    create_time TEXT              not null,
    update_time TEXT
);

create table bs_db.laser_cap
(
    id                  varchar(32)   not null comment '主键id'
        primary key,
    hardware_type       varchar(32)   null comment '硬件设备类型',
    plan_type           varchar(50)   not null comment '所属的任务类型',
    name                varchar(100)  not null comment '帽子名字',
    description         varchar(100)  null comment '描述',
    sum_path_num        int(5)        not null comment '总岛数',
    mode                varchar(10)   null comment '原始文件中对应的mode(区分导数相同时)',
    is_current          int(5)        not null comment '是否为当前型号(1：是 2：否)',
    send_num            int(5)        null comment '发射槽位数量',
    receive_num         int(5)        null comment '接收槽位数量',
    probe_XYZ           text          null comment '帽子探头坐标信息',
    light_configuration varchar(1000) null comment '光极排布描述',
    operation_process   varchar(1000) null comment '校准界面的操作流程',
    notice              varchar(1000) null comment '注意事项',
    wear_way            varchar(255)  null comment '佩戴方式',
    create_time         datetime      not null comment '创建时间',
    update_time         datetime      null comment '更新时间'
)
    comment '帽子信息' charset = utf8mb4;


create table main.t_laser_cap
(
    id                  INTEGER not null
        primary key,
    hardware_type       TEXT,
    plan_type           TEXT    not null,
    name                TEXT    not null,
    description         TEXT,
    sum_path_num        INTEGER not null,
    mode                TEXT,
    is_current          INTEGER not null,
    send_num            INTEGER,
    receive_num         INTEGER,
    probe_XYZ           TEXT,
    light_configuration TEXT,
    operation_process   TEXT,
    notice              TEXT,
    wear_way            TEXT,
    create_time         TEXT    not null,
    update_time         TEXT
);


create table bs_db.path
(
    id                varchar(32) not null
        primary key,
    laser_cap_id      varchar(32) not null comment '帽子id',
    channel           int(5)      not null comment '实际通道号',
    receive_channel   int(2)      not null comment '该通道位于所在接收板的第几个通道',
    send_module_id    int(3)      not null comment '通道对应的发射板所在的模组id',
    send_mb           int(2)      not null comment '通道对应的发射板所在的主板号',
    send_db           int(2)      not null comment '通道对应的发射板子板号',
    receive_module_id int(3)      not null comment '通道对应的接收板所在的模组id',
    receive_mb        int(2)      not null comment '通道对应的接收板所在主板号',
    receive_db        int(2)      not null comment '通道对应的接收板子板号',
    freq690           float(5, 2) not null comment '通道690载频',
    freq830           float(5, 2) not null comment '通道830载频'
)
    comment '帽子的通道对应关系' charset = utf8mb4;


create table main.t_path
(
    id                INTEGER not null
        primary key,
    laser_cap_id      INTEGER not null,
    channel           INTEGER not null,
    receive_channel   INTEGER not null,
    send_module_id    INTEGER not null,
    send_mb           INTEGER not null,
    send_db           INTEGER not null,
    receive_module_id INTEGER not null,
    receive_mb        INTEGER not null,
    receive_db        INTEGER not null,
    freq690           REAL    not null,
    freq830           REAL    not null
);


create table bs_db.patient_solution
(
    id          varchar(32) not null
        primary key,
    patient_id  varchar(32) not null comment '病人id',
    solution_id varchar(32) not null comment '解决方案id',
    order_num   int(2)      not null comment '方案顺序',
    create_time datetime    null comment '创建时间',
    update_time datetime    null comment '更新时间'
)
    comment '病人使用的默认方案' charset = utf8mb4;



create table main.t_patient_solution
(
    id          INTEGER not null
        primary key,
    patient_id  INTEGER not null,
    solution_id INTEGER not null,
    order_num   INTEGER not null,
    create_time TEXT,
    update_time TEXT
);


create table bs_db.plan
(
    id          varchar(32)   not null
        primary key,
    name        varchar(100)  not null comment '任务名',
    description varchar(200)  null comment '任务描述',
    time        int(5)        not null comment '总时长',
    type        varchar(50)   not null comment '任务类型',
    intro       varchar(255)  null comment '简介',
    details     varchar(2000) null comment '详情描述',
    is_internal tinyint(2)    not null comment '是否是内部任务(外部任务用于外部触发) 0否 1是',
    is_report   tinyint(2)    not null comment '是否出报告  0否 1是',
    is_default  tinyint(2)    not null comment '是否为默认任务 0否 1是',
    is_edit     tinyint(2)    not null comment '是否可编辑 0否 1是',
    create_time datetime      null,
    update_time datetime      null
)
    charset = utf8mb4;




create table main.t_plan
(
    id          INTEGER not null
        primary key,
    name        TEXT    not null,
    description TEXT,
    time        INTEGER not null,
    type        TEXT    not null,
    intro       TEXT,
    details     TEXT,
    is_internal INTEGER not null,
    is_report   INTEGER not null,
    is_default  INTEGER not null,
    is_edit     INTEGER not null,
    create_time TEXT,
    update_time TEXT
);

create table bs_db.product_authority
(
    id           varchar(32)  not null
        primary key,
    type         int(5)       not null comment '权限类型',
    name         varchar(100) not null comment '权限名称',
    subtype      int(5)       not null comment '子权限类型',
    subtype_name varchar(100) null comment '子权限名称'
)
    comment '设备权限信息' charset = utf8mb4;



create table main.t_product_authority
(
    id           INTEGER not null
        primary key,
    type         INTEGER not null,
    name         TEXT    not null,
    subtype      INTEGER not null,
    subtype_name TEXT
);

create table bs_db.product_info
(
    id                    varchar(32)   not null
        primary key,
    type                  int(5)        not null comment '产品型号(1：BS-2000 2：BS-3000 3：BS-5000 4：BS-7000)',
    name                  varchar(100)  not null comment '产品名称',
    authority_id          varchar(1000) null comment '产品权限(用“|”隔开)',
    is_current            int(5)        not null comment '是否为当前型号(1：是 2：否)',
    current_sampling_rate int(5)        not null comment '当前采样率'
)
    comment '产品型号信息' charset = utf8mb4;



create table main.t_product_info
(
    id                    INTEGER not null
        primary key,
    type                  INTEGER not null,
    name                  TEXT    not null,
    authority_id          TEXT,
    is_current            INTEGER not null,
    current_sampling_rate INTEGER not null
);



create table main.t_report_template
(
    id          INTEGER           not null
        primary key,
    name        TEXT              not null,
    plan_type   TEXT              not null,
    is_default  INTEGER default 0 not null,
    is_current  INTEGER default 0 not null,
    report      TEXT,
    is_delete   INTEGER default 2 not null,
    description TEXT,
    create_time TEXT              not null,
    update_time TEXT
);

create table bs_db.report_template
(
    id          varchar(32)          not null comment '主键id'
        primary key,
    name        varchar(255)         not null comment '报告模板的名字',
    plan_type   varchar(50)          not null comment '模板所属的任务类型',
    is_default  tinyint(2) default 0 not null comment '是否是系统默认任务 0否 1是',
    is_current  tinyint(2) default 0 not null comment '是否是当前模板 0否 1是',
    report      text                 null comment '报告模板信息',
    is_delete   tinyint(2) default 2 not null comment '是否已删除 1是 2否',
    description varchar(255)         null comment '描述',
    create_time datetime             not null comment '创建时间',
    update_time datetime             null comment '更新时间'
)
    comment '报告模板' charset = utf8mb4;


create table bs_db.solution
(
    id                    varchar(32)   not null
        primary key,
    plan_id               varchar(32)   not null comment '任务id',
    cap_id                varchar(32)   not null comment '帽子id',
    is_show               tinyint(2)    not null comment '是否展示  0否1是',
    name                  varchar(50)   not null comment '解决方案的名字',
    type                  varchar(50)   null comment '方案类型',
    matlab_name           varchar(50)   null comment '报告中matlab地形图参数文件名字',
    apply_group           varchar(255)  null comment '适用群体',
    apply_disease_intro   varchar(255)  null comment '适用疾病（简介）',
    apply_disease_details varchar(1000) null comment '适用疾病（详情）',
    notice                varchar(1000) null comment '注意事项',
    cite                  text          null comment '参考文献',
    intro                 varchar(1000) null comment '简介',
    hardware_type         varchar(100)  null comment '硬件设备类型',
    description           varchar(100)  null comment '描述',
    create_time           datetime      not null comment '创建时间',
    update_time           datetime      null comment '更新时间'
)
    comment ' 解决方案（任务+帽子）' charset = utf8mb4;


create table main.t_solution
(
    id                    INTEGER not null
        primary key,
    plan_id               INTEGER not null,
    cap_id                INTEGER not null,
    is_show               INTEGER not null,
    name                  TEXT    not null,
    type                  TEXT,
    matlab_name           TEXT,
    apply_group           TEXT,
    apply_disease_intro   TEXT,
    apply_disease_details TEXT,
    notice                TEXT,
    cite                  TEXT,
    intro                 TEXT,
    hardware_type         TEXT,
    description           TEXT,
    create_time           TEXT    not null,
    update_time           TEXT
);

create table bs_db.task
(
    id          varchar(32)  not null
        primary key,
    plan_id     varchar(32)  not null comment '任务id',
    task_name   varchar(100) not null comment '任务阶段（指导语、基准期等等）',
    description varchar(200) null comment '描述',
    task_type   int(2)       not null comment '任务阶段类型（0指导语 1基限期 2任务期 3恢复期）',
    task_index  int(2)       not null comment '顺序',
    task_time   int(5)       not null comment '时长',
    mark        varchar(5)   null comment 'mark标记',
    create_time datetime     not null comment '创建时间',
    update_time datetime     null comment '更新时间'
)
    charset = utf8mb4;



create table main.t_task
(
    id          INTEGER not null
        primary key,
    plan_id     INTEGER not null,
    task_name   TEXT    not null,
    description TEXT,
    task_type   INTEGER not null,
    task_index  INTEGER not null,
    task_time   INTEGER not null,
    mark        TEXT,
    create_time TEXT    not null,
    update_time TEXT
);

create table bs_db.task_content
(
    id           varchar(32)   not null
        primary key,
    task_id      varchar(32)   not null comment '关联task表或者task_item表的id',
    content_type varchar(10)   not null comment '类型（音频、图片、文字）',
    old_name     varchar(100)  null comment '原本的文件名',
    current_name varchar(200)  null comment '文件当前最新的名字',
    path         varchar(1000) null comment '音频或者图片的路径',
    content      varchar(200)  null comment '文字内容',
    description  varchar(30)   null comment '描述',
    create_time  datetime      not null comment '创建时间',
    update_time  datetime      null comment '更新时间'
)
    charset = utf8mb4;



create table main.t_task_content
(
    id           INTEGER not null
        primary key,
    task_id      INTEGER not null,
    content_type TEXT    not null,
    old_name     TEXT,
    current_name TEXT,
    path         TEXT,
    content      TEXT,
    description  TEXT,
    create_time  TEXT    not null,
    update_time  TEXT
);

create table bs_db.task_item
(
    id         varchar(32) not null
        primary key,
    task_id    varchar(32) not null comment '任务主表id',
    item       varchar(50) null comment '子任务具体内容的关键字',
    item_name  varchar(50) not null comment '子任务具体内容',
    item_index int(2)      not null comment '子任务顺序',
    item_time  int(5)      not null comment '子任务时长',
    is_current int(2)      not null comment '是否是当前默认 0否 1是'
)
    charset = utf8mb4;



create table main.t_task_item
(
    id         INTEGER not null
        primary key,
    task_id    INTEGER not null,
    item       TEXT,
    item_name  TEXT    not null,
    item_index INTEGER not null,
    item_time  INTEGER not null,
    is_current INTEGER not null
);

create table bs_db.test
(
    id                  varchar(32)      not null
        primary key,
    patient_id          varchar(32)      not null comment '病人id',
    patient_name        varchar(50)      not null comment '生成记录时的病人名字（后续病人名字可能会变）',
    solution_id         varchar(32)      not null comment '解决方案id',
    status              varchar(10)      not null comment '测试状态(准备测试 正在测试  暂停测试 已完成  已取消  5异常取消)',
    test_type           varchar(10)      not null comment '任务类型(1：临床 2：临床扩展 3：科研  4：科研扩展)',
    sampling_rate       int(5)           null comment '采样率',
    choose_channel      varchar(1000)    null comment '选择的通道',
    system_pass_channel varchar(1000)    null comment '系统坏导识别算法通过的通道',
    is_exist_report     int(2) default 2 not null comment '是否已生成报告文件（1是 2否）',
    is_useful           varchar(5)       null comment '是否是正常数据（1 未知 2 是  3否）',
    is_delete           int(2) default 2 not null comment '是否已经删除（1是 2否）',
    start_time          datetime         not null comment '开始时间',
    end_time            datetime         null comment '结束时间'
)
    comment '测试记录表' charset = utf8mb4;



create table main.t_test
(
    id                  INTEGER           not null
        primary key,
    patient_id          INTEGER           not null,
    patient_name        TEXT              not null,
    solution_id         INTEGER           not null,
    status              TEXT              not null,
    test_type           TEXT              not null,
    sampling_rate       INTEGER,
    choose_channel      TEXT,
    system_pass_channel TEXT,
    is_exist_report     INTEGER default 2 not null,
    is_useful           TEXT,
    is_delete           INTEGER default 2 not null,
    start_time          TEXT              not null,
    end_time            TEXT
);




```
