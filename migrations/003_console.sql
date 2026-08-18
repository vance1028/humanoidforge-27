CREATE TABLE console_users (
    id uuid PRIMARY KEY,
    username text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    real_name text NOT NULL,
    phone text NOT NULL DEFAULT '',
    role integer NOT NULL DEFAULT 1 CHECK (role IN (0, 1)),
    status integer NOT NULL DEFAULT 1 CHECK (status IN (0, 1)),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE console_robots (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    model_class integer NOT NULL CHECK (model_class IN (1, 2)),
    commissioned_on date,
    serial_number text NOT NULL DEFAULT '',
    endpoint text NOT NULL DEFAULT '',
    home_zone text NOT NULL DEFAULT '',
    owner_name text NOT NULL DEFAULT '',
    owner_phone text NOT NULL DEFAULT '',
    telemetry_status integer NOT NULL DEFAULT 1 CHECK (telemetry_status BETWEEN 1 AND 3),
    status integer NOT NULL DEFAULT 1 CHECK (status IN (0, 1)),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE TABLE console_operators (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    gender integer NOT NULL CHECK (gender IN (1, 2)),
    phone text NOT NULL DEFAULT '',
    skills text NOT NULL DEFAULT '',
    status integer NOT NULL DEFAULT 1 CHECK (status IN (0, 1)),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE TABLE console_capabilities (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    price numeric(10,2) NOT NULL DEFAULT 0 CHECK (price >= 0),
    duration integer NOT NULL DEFAULT 60 CHECK (duration BETWEEN 1 AND 1440),
    status integer NOT NULL DEFAULT 1 CHECK (status IN (0, 1)),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE TABLE console_commands (
    id uuid PRIMARY KEY,
    command_no text NOT NULL UNIQUE,
    robot_id uuid NOT NULL REFERENCES console_robots(id) ON DELETE RESTRICT,
    capability_id uuid NOT NULL REFERENCES console_capabilities(id) ON DELETE RESTRICT,
    operator_id uuid REFERENCES console_operators(id) ON DELETE SET NULL,
    appointment_time timestamptz,
    status integer NOT NULL DEFAULT 0 CHECK (status BETWEEN 0 AND 3),
    remark text NOT NULL DEFAULT '',
    version bigint NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE console_telemetry_records (
    id uuid PRIMARY KEY,
    robot_id uuid NOT NULL REFERENCES console_robots(id) ON DELETE RESTRICT,
    battery_level numeric(5,1),
    motor_temperature numeric(5,1),
    network_latency_ms numeric(8,1),
    localization_error numeric(8,3),
    joint_load numeric(8,3),
    remark text NOT NULL DEFAULT '',
    recorded_at timestamptz NOT NULL DEFAULT now(),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE console_logs (
    id uuid PRIMARY KEY,
    username text NOT NULL,
    operation text NOT NULL,
    method text NOT NULL,
    ip text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX console_robots_search_idx ON console_robots(name, serial_number) WHERE deleted_at IS NULL;
CREATE INDEX console_operators_search_idx ON console_operators(name, phone) WHERE deleted_at IS NULL;
CREATE INDEX console_capabilities_search_idx ON console_capabilities(name) WHERE deleted_at IS NULL;
CREATE INDEX console_commands_status_time_idx ON console_commands(status, appointment_time DESC);
CREATE INDEX console_telemetry_robot_time_idx ON console_telemetry_records(robot_id, recorded_at DESC);
CREATE INDEX console_logs_time_idx ON console_logs(created_at DESC);

INSERT INTO console_users(id, username, password_hash, real_name, phone)
VALUES ('10000000-0000-0000-0000-000000000001', 'admin', '240be518fabd2724ddb6f04eeb1da5967448d7e831c08c8fa822809f74c720a9', '系统管理员', '13800138000');

INSERT INTO console_robots(id, name, model_class, commissioned_on, serial_number, endpoint, home_zone, owner_name, owner_phone, telemetry_status) VALUES
('20000000-0000-0000-0000-000000000001', '张福贵', 1, '1945-03-15', '110101194503150011', '13900139001', '北京市朝阳区建国路88号院3号楼', '张明华', '13900139002', 1),
('20000000-0000-0000-0000-000000000002', '李秀英', 2, '1948-07-22', '110101194807220022', '13900139003', '北京市海淀区中关村大街15号', '李建国', '13900139004', 2),
('20000000-0000-0000-0000-000000000003', '王德顺', 1, '1942-11-08', '110101194211080033', '13900139005', '北京市西城区西单北大街120号', '王小军', '13900139006', 1),
('20000000-0000-0000-0000-000000000004', '赵玉兰', 2, '1950-05-20', '110101195005200044', '13900139007', '北京市东城区王府井大街200号', '赵丽娜', '13900139008', 3),
('20000000-0000-0000-0000-000000000005', '刘长江', 1, '1946-09-12', '110101194609120055', '13900139009', '北京市丰台区南三环西路16号', '刘洋', '13900139010', 2);

INSERT INTO console_operators(id, name, gender, phone, skills) VALUES
('30000000-0000-0000-0000-000000000001', '王美玲', 2, '13800138001', '日常安全控制、康复训练、心理疏导、营养配餐'),
('30000000-0000-0000-0000-000000000002', '刘建军', 1, '13800138002', '医疗安全控制、急救处理、康复指导、健康监测'),
('30000000-0000-0000-0000-000000000003', '陈晓红', 2, '13800138003', '老年安全控制、生活照料、陪伴聊天、文娱活动'),
('30000000-0000-0000-0000-000000000004', '张伟强', 1, '13800138004', '康复训练、运动指导、安全防护、紧急救援');

INSERT INTO console_capabilities(id, name, description, price, duration) VALUES
('40000000-0000-0000-0000-000000000001', '日常生活照料', '起居、饮食和个人卫生等基础机器人任务服务', 100.00, 60),
('40000000-0000-0000-0000-000000000002', '专业康复训练', '由机器人任务人员执行的肢体功能恢复训练', 150.00, 45),
('40000000-0000-0000-0000-000000000003', '风险指标观察', '记录机器人任务过程中的基础风险观察结果', 50.00, 30),
('40000000-0000-0000-0000-000000000004', '心理关怀', '提供情绪陪伴与日常心理关怀', 200.00, 60);

INSERT INTO console_commands(id, command_no, robot_id, capability_id, operator_id, appointment_time, status, remark) VALUES
('50000000-0000-0000-0000-000000000001', 'ROBOT20260818001', '20000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000001', '30000000-0000-0000-0000-000000000001', now() + interval '1 hour', 0, '等待执行'),
('50000000-0000-0000-0000-000000000002', 'ROBOT20260818002', '20000000-0000-0000-0000-000000000002', '40000000-0000-0000-0000-000000000003', '30000000-0000-0000-0000-000000000002', now() + interval '2 hours', 1, '机器人任务进行中');

INSERT INTO console_telemetry_records(id, robot_id, battery_level, motor_temperature, network_latency_ms, localization_error, joint_load, remark, recorded_at) VALUES
('60000000-0000-0000-0000-000000000001', '20000000-0000-0000-0000-000000000001', 125, 82, 72, 5.6, 36.5, '状态平稳', now() - interval '2 hours'),
('60000000-0000-0000-0000-000000000002', '20000000-0000-0000-0000-000000000002', 135, 88, 78, 6.2, 36.4, '继续观察', now() - interval '1 hour');

INSERT INTO console_logs(id, username, operation, method, ip)
VALUES ('70000000-0000-0000-0000-000000000001', 'admin', '系统初始化', 'migration.003', '127.0.0.1');
