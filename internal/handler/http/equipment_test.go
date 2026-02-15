package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/4otis/eq-parsing-service/internal/adapter/repo/postgres"
	"github.com/4otis/eq-parsing-service/internal/cases"
	"github.com/4otis/eq-parsing-service/internal/dto"
	"github.com/4otis/eq-parsing-service/internal/entity"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ory/dockertest/v3"
	"github.com/ory/dockertest/v3/docker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestEquipmentHandler_GetWithPagination_Integration(t *testing.T) {
	pool, err := dockertest.NewPool("")
	require.NoError(t, err, "failed to connect to docker")

	resource, err := pool.RunWithOptions(&dockertest.RunOptions{
		Repository: "postgres",
		Tag:        "15",
		Env: []string{
			"POSTGRES_USER=test",
			"POSTGRES_PASSWORD=test",
			"POSTGRES_DB=testdb",
			"listen_addresses = '*'",
		},
	}, func(config *docker.HostConfig) {
		config.AutoRemove = true
		config.RestartPolicy = docker.RestartPolicy{Name: "no"}
	})
	require.NoError(t, err, "failed to start postgres container")

	defer func() {
		if err := pool.Purge(resource); err != nil {
			t.Logf("failed to purge resource: %v", err)
		}
	}()

	var dbPool *pgxpool.Pool
	if err := pool.Retry(func() error {
		dsn := fmt.Sprintf("postgres://test:test@localhost:%s/testdb?sslmode=disable", resource.GetPort("5432/tcp"))
		dbPool, err = pgxpool.New(context.Background(), dsn)
		if err != nil {
			return err
		}
		return dbPool.Ping(context.Background())
	}); err != nil {
		require.NoError(t, err, "failed to connect to database")
	}
	defer dbPool.Close()

	migrationSQL := `
	CREATE TABLE equipments(
		id SERIAL PRIMARY KEY,
		n INTEGER NOT NULL,
		mqtt VARCHAR(255) NOT NULL,
		invid VARCHAR(255) NOT NULL,
		unit_guid VARCHAR(255) NOT NULL,
		msg_id VARCHAR(255) NOT NULL,
		text TEXT NOT NULL,
		context TEXT NOT NULL,
		class VARCHAR(10) NOT NULL,
		level INTEGER NOT NULL DEFAULT 100,
		area VARCHAR(10) NOT NULL DEFAULT 'LOCAL',
		addr VARCHAR(255) NOT NULL,
		block VARCHAR(255) NOT NULL,
		type VARCHAR(255) NOT NULL,
		bit INTEGER CHECK (bit >= 0) NOT NULL,
		invert_bit BOOLEAN NOT NULL DEFAULT false,
		UNIQUE(unit_guid, n)
	);

	CREATE INDEX idx_equipments_unit_guid ON equipments(unit_guid);
	CREATE INDEX idx_equipments_unit_guid_desc ON equipments(unit_guid DESC);
	`
	_, err = dbPool.Exec(context.Background(), migrationSQL)
	require.NoError(t, err, "failed to create table")

	testData := []*entity.EquipmentRecord{
		{N: 1, MQTT: "m1", InvID: "i1", UnitGUID: "group1", MsgID: "101", Text: "t1", Class: "c1", Context: "ctx1", Level: 1, Area: "a1", Addr: "addr1", Block: "b1", Type: "type1", Bit: 0, InvertBit: false},
		{N: 2, MQTT: "m2", InvID: "i2", UnitGUID: "group1", MsgID: "102", Text: "t2", Class: "c2", Context: "ctx2", Level: 2, Area: "a2", Addr: "addr2", Block: "b2", Type: "type2", Bit: 1, InvertBit: true},

		{N: 1, MQTT: "m3", InvID: "i3", UnitGUID: "group2", MsgID: "103", Text: "t3", Class: "c3", Context: "ctx3", Level: 3, Area: "a3", Addr: "addr3", Block: "b3", Type: "type3", Bit: 2, InvertBit: false},
		{N: 2, MQTT: "m4", InvID: "i4", UnitGUID: "group2", MsgID: "104", Text: "t4", Class: "c4", Context: "ctx4", Level: 4, Area: "a4", Addr: "addr4", Block: "b4", Type: "type4", Bit: 3, InvertBit: true},
		{N: 3, MQTT: "m5", InvID: "i5", UnitGUID: "group2", MsgID: "105", Text: "t5", Class: "c5", Context: "ctx5", Level: 5, Area: "a5", Addr: "addr5", Block: "b5", Type: "type5", Bit: 4, InvertBit: false},
		{N: 4, MQTT: "m6", InvID: "i6", UnitGUID: "group2", MsgID: "106", Text: "t6", Class: "c6", Context: "ctx6", Level: 6, Area: "a6", Addr: "addr6", Block: "b6", Type: "type6", Bit: 5, InvertBit: true},

		{N: 1, MQTT: "m7", InvID: "i7", UnitGUID: "group3", MsgID: "107", Text: "t7", Class: "c7", Context: "ctx7", Level: 7, Area: "a7", Addr: "addr7", Block: "b7", Type: "type7", Bit: 6, InvertBit: false},
	}
	for _, rec := range testData {
		query := `INSERT INTO equipments (n, mqtt, invid, unit_guid, msg_id, text, class, context, level, area, addr, block, type, bit, invert_bit) 
		          VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`
		_, err := dbPool.Exec(context.Background(), query,
			rec.N, rec.MQTT, rec.InvID, rec.UnitGUID, rec.MsgID,
			rec.Text, rec.Class, rec.Context, rec.Level, rec.Area,
			rec.Addr, rec.Block, rec.Type, rec.Bit, rec.InvertBit,
		)
		require.NoError(t, err, "failed to insert test record")
	}

	logger := zap.NewNop()
	equipmentRepo := postgres.NewEquipmentRepo(dbPool)
	equipmentUC := cases.NewEquipmentUseCase(equipmentRepo, logger)
	handler := NewEquipmentHandler(logger, dbPool, equipmentUC)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /equipment", handler.GetWithPagination)

	ts := httptest.NewServer(mux)
	defer ts.Close()

	tests := []struct {
		name           string
		page           string
		limit          string
		expectedStatus int
		expectedCount  int
		expectedTotal  int
		checkFunc      func(t *testing.T, body []byte)
	}{
		{
			name:           "valid first page with limit 2",
			page:           "1",
			limit:          "2",
			expectedStatus: http.StatusOK,
			checkFunc: func(t *testing.T, body []byte) {
				var resp dto.EquipmentsResponse
				err := json.Unmarshal(body, &resp)
				assert.NoError(t, err)
				// Пагинация по группам unit_guid: лимит = 2 группы, страница 1 -> должны получить записи для групп с наибольшими unit_guid.
				// unit_guid: group3 (1 запись), group2 (4 записи). Так как лимит 2 группы, возьмём group3 и group2.
				// Всего 1+4 = 5 записей.
				assert.Len(t, resp.Equipments, 5, "should return 5 records (group3+group2)")

				// Проверим сортировку: все записи group3 должны идти первыми (unit_guid DESC), затем group2.
				// Для простоты проверим, что первые 1 имеют unit_guid "group3", остальные "group2".
				for i := 0; i < 1; i++ {
					assert.Equal(t, "group3", resp.Equipments[i].UnitGUID)
				}
				for i := 1; i < 5; i++ {
					assert.Equal(t, "group2", resp.Equipments[i].UnitGUID)
				}
			},
		},
		{
			name:           "valid second page with limit 2",
			page:           "2",
			limit:          "2",
			expectedStatus: http.StatusOK,
			checkFunc: func(t *testing.T, body []byte) {
				var resp dto.EquipmentsResponse
				err := json.Unmarshal(body, &resp)
				assert.NoError(t, err)
				// Вторая страница: группы, начиная с третьей по счёту. У нас всего три группы: group3, group2, group1.
				// Первая страница взяла group3 и group2, вторая страница должна взять group1 (2 записи).
				assert.Len(t, resp.Equipments, 2, "should return 2 records (group1)")
				for _, eq := range resp.Equipments {
					assert.Equal(t, "group1", eq.UnitGUID)
				}
			},
		},
		{
			name:           "page out of range (page=3, limit=2)",
			page:           "3",
			limit:          "2",
			expectedStatus: http.StatusOK,
			checkFunc: func(t *testing.T, body []byte) {
				var resp dto.EquipmentsResponse
				err := json.Unmarshal(body, &resp)
				assert.NoError(t, err)
				assert.Empty(t, resp.Equipments, "should return empty slice")
			},
		},
		{
			name:           "invalid page param (non-numeric)",
			page:           "abc",
			limit:          "2",
			expectedStatus: http.StatusBadRequest,
			checkFunc: func(t *testing.T, body []byte) {
				assert.Contains(t, string(body), "invalid page param")
			},
		},
		{
			name:           "invalid limit param (zero)",
			page:           "1",
			limit:          "0",
			expectedStatus: http.StatusBadRequest,
			checkFunc: func(t *testing.T, body []byte) {
				assert.Contains(t, string(body), "invalid limit param")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := ts.URL + "/equipment?page=" + tt.page + "&limit=" + tt.limit
			resp, err := http.Get(url)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tt.expectedStatus, resp.StatusCode)

			buf := new(bytes.Buffer)
			_, err = buf.ReadFrom(resp.Body)
			require.NoError(t, err)

			if tt.checkFunc != nil {
				tt.checkFunc(t, buf.Bytes())
			}
		})
	}
}
