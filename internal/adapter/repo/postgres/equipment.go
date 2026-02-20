package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/4otis/eq-parsing-service/internal/entity"
	"github.com/4otis/eq-parsing-service/internal/port/repo"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ repo.EquipmentRepo = (*EquipmentRepo)(nil)

type EquipmentRepo struct {
	pool *pgxpool.Pool
}

func NewEquipmentRepo(pool *pgxpool.Pool) *EquipmentRepo {
	return &EquipmentRepo{
		pool: pool,
	}
}

func (r *EquipmentRepo) Create(ctx context.Context, eq entity.EquipmentRecord) error {
	query := `
        INSERT INTO equipments (
            n, mqtt, invid, unit_guid, msg_id,
            text, class, "context", level, area,
			addr, block, type, bit, invert_bit
        ) VALUES (
            $1, $2, $3, $4, $5,
            $6, $7, $8, $9, $10,
            $11, $12, $13, $14, $15
        );
    `

	_, err := r.pool.Exec(ctx, query,
		eq.N,
		eq.MQTT,
		eq.InvID,
		eq.UnitGUID,
		eq.MsgID,

		eq.Text,
		eq.Class,
		eq.Context,
		eq.Level,
		eq.Area,

		eq.Addr,
		eq.Block,
		eq.Type,
		eq.Bit,
		eq.InvertBit,
	)
	if err != nil {
		return fmt.Errorf("failed to insert data into equipments: %w", err)
	}

	return nil
}

func (r *EquipmentRepo) CreateOrUpdate(ctx context.Context, eq entity.EquipmentRecord) error {
	query := `
        INSERT INTO equipments (
            n, mqtt, invid, unit_guid, msg_id,
            text, class, "context", level, area,
			addr, block, type, bit, invert_bit
        ) VALUES (
            $1, $2, $3, $4, $5,
            $6, $7, $8, $9, $10,
            $11, $12, $13, $14, $15
        )
		ON CONFLICT (unit_guid, msg_id) DO UPDATE SET
            mqtt = EXCLUDED.mqtt,
            invid = EXCLUDED.invid,
            msg_id = EXCLUDED.msg_id,
            text = EXCLUDED.text,
            class = EXCLUDED.class,
            "context" = EXCLUDED."context",
            level = EXCLUDED.level,
            area = EXCLUDED.area,
            addr = EXCLUDED.addr,
            block = EXCLUDED.block,
            type = EXCLUDED.type,
            bit = EXCLUDED.bit,
            invert_bit = EXCLUDED.invert_bit;
    `

	_, err := r.pool.Exec(ctx, query,
		eq.N,
		eq.MQTT,
		eq.InvID,
		eq.UnitGUID,
		eq.MsgID,

		eq.Text,
		eq.Class,
		eq.Context,
		eq.Level,
		eq.Area,

		eq.Addr,
		eq.Block,
		eq.Type,
		eq.Bit,
		eq.InvertBit,
	)
	if err != nil {
		return fmt.Errorf("failed to insert data into equipments: %w", err)
	}

	return nil
}

func (r *EquipmentRepo) BulkCreateOrUpdate(ctx context.Context, records []entity.EquipmentRecord) error {
	if len(records) == 0 {
		return nil
	}

	const paramsPerRecord = 15
	const batchSize = 1000

	for i := 0; i < len(records); i += batchSize {
		end := i + batchSize
		if end > len(records) {
			end = len(records)
		}
		batch := records[i:end]

		valueStrings := make([]string, 0, len(batch))
		args := make([]interface{}, 0, len(batch)*paramsPerRecord)

		for j, rec := range batch {
			offset := j * paramsPerRecord
			placeholders := []string{
				fmt.Sprintf("$%d", offset+1),  // n
				fmt.Sprintf("$%d", offset+2),  // mqtt
				fmt.Sprintf("$%d", offset+3),  // invid
				fmt.Sprintf("$%d", offset+4),  // unit_guid
				fmt.Sprintf("$%d", offset+5),  // msg_id
				fmt.Sprintf("$%d", offset+6),  // text
				fmt.Sprintf("$%d", offset+7),  // class
				fmt.Sprintf("$%d", offset+8),  // "context"
				fmt.Sprintf("$%d", offset+9),  // level
				fmt.Sprintf("$%d", offset+10), // area
				fmt.Sprintf("$%d", offset+11), // addr
				fmt.Sprintf("$%d", offset+12), // block
				fmt.Sprintf("$%d", offset+13), // type
				fmt.Sprintf("$%d", offset+14), // bit
				fmt.Sprintf("$%d", offset+15), // invert_bit
			}
			valueStrings = append(valueStrings, "("+strings.Join(placeholders, ", ")+")")
			args = append(args,
				rec.N, rec.MQTT, rec.InvID, rec.UnitGUID, rec.MsgID,
				rec.Text, rec.Class, rec.Context, rec.Level, rec.Area,
				rec.Addr, rec.Block, rec.Type, rec.Bit, rec.InvertBit,
			)
		}

		query := fmt.Sprintf(`
            INSERT INTO equipments (
                n, mqtt, invid, unit_guid, msg_id,
                text, class, "context", level, area,
                addr, block, type, bit, invert_bit
            ) VALUES %s
            ON CONFLICT (unit_guid, msg_id) DO UPDATE SET
                mqtt = EXCLUDED.mqtt,
                invid = EXCLUDED.invid,
                msg_id = EXCLUDED.msg_id,
                text = EXCLUDED.text,
                class = EXCLUDED.class,
                "context" = EXCLUDED."context",
                level = EXCLUDED.level,
                area = EXCLUDED.area,
                addr = EXCLUDED.addr,
                block = EXCLUDED.block,
                type = EXCLUDED.type,
                bit = EXCLUDED.bit,
                invert_bit = EXCLUDED.invert_bit;
        `, strings.Join(valueStrings, ", "))

		_, err := r.pool.Exec(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("failed to bulk insert equipments (batch %d-%d): %w", i, end, err)
		}
	}
	return nil
}

func (r *EquipmentRepo) ReadByGUID(ctx context.Context, guid string) ([]*entity.EquipmentRecord, error) {
	equipment := make([]*entity.EquipmentRecord, 0)

	query := `
	SELECT 	
		id, n, mqtt, invid, unit_guid ,
		msg_id, text, "context", class, level,
		area, addr, block, type, bit, invert_bit
	FROM equipments
	WHERE unit_guid=$1;
	`

	rows, err := r.pool.Query(ctx, query, guid)
	if err != nil {
		return nil, fmt.Errorf("failed to select equipment (by guid: %v): %w", guid, err)
	}

	defer rows.Close()

	for rows.Next() {
		e := &entity.EquipmentRecord{}
		err := rows.Scan(
			&e.ID,
			&e.N,
			&e.MQTT,
			&e.InvID,
			&e.UnitGUID,
			&e.MsgID,
			&e.Text,
			&e.Context,
			&e.Class,
			&e.Level,
			&e.Area,
			&e.Addr,
			&e.Block,
			&e.Type,
			&e.Bit,
			&e.InvertBit,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan equipment from rows: %w", err)
		}
		equipment = append(equipment, e)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error while iterating equipment rows: %w", err)
	}

	if len(equipment) == 0 {
		return nil, entity.ErrEquipmentNotFound
	}

	return equipment, nil
}

func (r *EquipmentRepo) ReadWithPagination(ctx context.Context, page, limit int) ([]*entity.EquipmentRecord, int, error) {
	query := `
	SELECT COUNT(*)
	FROM equipments;
	`
	totalEquipments := 0

	err := r.pool.QueryRow(ctx, query).Scan(&totalEquipments)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count equipments: %w", err)
	}

	equipments := make([]*entity.EquipmentRecord, 0, limit)

	if totalEquipments == 0 {
		return equipments, totalEquipments, entity.ErrEquipmentNotFound
	}

	query = `
	SELECT 
		id, n, mqtt, invid, e.unit_guid ,
		msg_id, text, "context", class, level,
		area, addr, block, type, bit, invert_bit
	FROM equipments e
	JOIN (
		SELECT DISTINCT unit_guid
		FROM equipments
		ORDER BY unit_guid DESC
		LIMIT $1 OFFSET $2
	) AS unit_group 
	ON e.unit_guid=unit_group.unit_guid
	ORDER BY e.unit_guid DESC;
	`

	offset := (page - 1) * limit
	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query incident: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		e := &entity.EquipmentRecord{}
		err := rows.Scan(
			&e.ID,
			&e.N,
			&e.MQTT,
			&e.InvID,
			&e.UnitGUID,
			&e.MsgID,
			&e.Text,
			&e.Context,
			&e.Class,
			&e.Level,
			&e.Area,
			&e.Addr,
			&e.Block,
			&e.Type,
			&e.Bit,
			&e.InvertBit,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan equipment from rows: %w", err)
		}
		equipments = append(equipments, e)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error while iterating equipment rows: %w", err)
	}

	return equipments, totalEquipments, nil
}
