package console

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

func (s *Store) RobotPage(ctx context.Context, current, size int, keyword string) (Page[Robot], error) {
	current, size, offset := pageBounds(current, size)
	keyword = "%" + strings.TrimSpace(keyword) + "%"
	page := Page[Robot]{Records: make([]Robot, 0), Current: current, Size: size}
	rows, err := s.pool.Query(ctx, `SELECT id,name,model_class,commissioned_on,serial_number,endpoint,home_zone,owner_name,owner_phone,telemetry_status,status
		FROM console_robots WHERE deleted_at IS NULL AND (name ILIKE $1 OR serial_number ILIKE $1)
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`, keyword, size, offset)
	if err != nil {
		return page, fmt.Errorf("查询机器人设备列表: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item Robot
		var date *time.Time
		if err := rows.Scan(&item.ID, &item.Name, &item.ModelClass, &date, &item.SerialNumber, &item.Endpoint, &item.HomeZone, &item.OwnerName, &item.OwnerPhone, &item.TelemetryStatus, &item.Status); err != nil {
			return page, fmt.Errorf("读取机器人设备信息: %w", err)
		}
		item.CommissionedOn = formatDate(date)
		page.Records = append(page.Records, item)
	}
	if err := rows.Err(); err != nil {
		return page, fmt.Errorf("读取机器人设备列表: %w", err)
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM console_robots WHERE deleted_at IS NULL AND (name ILIKE $1 OR serial_number ILIKE $1)`, keyword).Scan(&page.Total); err != nil {
		return page, fmt.Errorf("统计机器人设备数量: %w", err)
	}
	return page, nil
}

func (s *Store) RobotList(ctx context.Context) ([]Robot, error) {
	page, err := s.RobotPage(ctx, 1, 100, "")
	return page.Records, err
}

func (s *Store) RobotByID(ctx context.Context, id string) (Robot, error) {
	var item Robot
	var date *time.Time
	err := s.pool.QueryRow(ctx, `SELECT id,name,model_class,commissioned_on,serial_number,endpoint,home_zone,owner_name,owner_phone,telemetry_status,status
		FROM console_robots WHERE id=$1 AND deleted_at IS NULL`, id).Scan(
		&item.ID, &item.Name, &item.ModelClass, &date, &item.SerialNumber, &item.Endpoint, &item.HomeZone, &item.OwnerName, &item.OwnerPhone, &item.TelemetryStatus, &item.Status,
	)
	item.CommissionedOn = formatDate(date)
	return item, wrap("查询机器人设备", err)
}

func (s *Store) CreateRobot(ctx context.Context, item Robot) (Robot, error) {
	item.ID = uuid.NewString()
	_, err := s.pool.Exec(ctx, `INSERT INTO console_robots(id,name,model_class,commissioned_on,serial_number,endpoint,home_zone,owner_name,owner_phone,telemetry_status,status)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, item.ID, strings.TrimSpace(item.Name), item.ModelClass, parseDate(item.CommissionedOn), item.SerialNumber, item.Endpoint, item.HomeZone, item.OwnerName, item.OwnerPhone, item.TelemetryStatus, item.Status)
	return item, wrap("新增机器人设备", err)
}

func (s *Store) UpdateRobot(ctx context.Context, item Robot) error {
	tag, err := s.pool.Exec(ctx, `UPDATE console_robots SET name=$1,model_class=$2,commissioned_on=$3,serial_number=$4,endpoint=$5,home_zone=$6,owner_name=$7,owner_phone=$8,telemetry_status=$9,status=$10,updated_at=now()
		WHERE id=$11 AND deleted_at IS NULL`, strings.TrimSpace(item.Name), item.ModelClass, parseDate(item.CommissionedOn), item.SerialNumber, item.Endpoint, item.HomeZone, item.OwnerName, item.OwnerPhone, item.TelemetryStatus, item.Status, item.ID)
	if err == nil && tag.RowsAffected() != 1 {
		return fmt.Errorf("更新机器人设备: 记录不存在")
	}
	return wrap("更新机器人设备", err)
}

func (s *Store) DeleteRobot(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `UPDATE console_robots SET deleted_at=now(),updated_at=now() WHERE id=$1 AND deleted_at IS NULL`, id)
	if err == nil && tag.RowsAffected() != 1 {
		return fmt.Errorf("删除机器人设备: 记录不存在")
	}
	return wrap("删除机器人设备", err)
}
