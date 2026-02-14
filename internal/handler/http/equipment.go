package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/4otis/eq-parsing-service/internal/cases"
	"github.com/4otis/eq-parsing-service/internal/dto"
	"github.com/4otis/eq-parsing-service/internal/entity"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type EquipmentHandler struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
	uc     cases.EquipmentUseCase
}

func NewEquipmentHandler(logger *zap.Logger, pool *pgxpool.Pool, uc cases.EquipmentUseCase) *EquipmentHandler {
	return &EquipmentHandler{
		pool:   pool,
		logger: logger,
		uc:     uc,
	}
}

// GetWithPagination возвращает список оборудования с пагинацией
// @Summary      Получение оборудования с пагинацией
// @Description  Возвращает постраничный список оборудования
// @Tags         equipment
// @Accept       json
// @Produce      json
// @Param        page   query     int  true  "Номер страницы (начиная с 1)"
// @Param        limit  query     int  true  "Количество элементов на странице"
// @Success      200    {object}  dto.EquipmentsResponse
// @Failure      400    {string}  string  "invalid page param"  // или "invalid limit param"
// @Failure      404    {string}  string  "equipment not found"
// @Failure      500    {string}  string  "failed to get equipment with pagination"
// @Router       /api/v1/equipment [get]
func (h *EquipmentHandler) GetWithPagination(w http.ResponseWriter, r *http.Request) {
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page <= 0 {
		h.logger.Debug("failed to atoi page param",
			zap.String("page", r.URL.Query().Get("page")),
			zap.Error(err),
		)

		http.Error(w, "invalid page param", http.StatusBadRequest)
		return
	}

	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit <= 0 {
		h.logger.Debug("failed to atoi limit param",
			zap.String("page", r.URL.Query().Get("limit")),
			zap.Error(err),
		)

		http.Error(w, "invalid limit param", http.StatusBadRequest)
		return
	}

	equipmentData, err := h.uc.GetWithPagination(r.Context(), page, limit)
	if err != nil {
		h.logger.Error("failed to get equipment with pagination",
			zap.Error(err),
			zap.Int("page", page),
			zap.Int("limit", limit))

		if errors.Is(err, entity.ErrEquipmentNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, "failed to get equipment with pagination", http.StatusInternalServerError)
		}
		return
	}

	response := transformEquipmentCollectionToDTO(equipmentData)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		http.Error(w, "failde to encode response", http.StatusInternalServerError)
	}
}

func transformEquipmentCollectionToDTO(eq []*entity.EquipmentRecord) *dto.EquipmentsResponse {
	equipments := make([]dto.Equipment, 0)
	for _, rec := range eq {
		equipment := dto.Equipment{
			N:         rec.N,
			MQTT:      rec.MQTT,
			InvID:     rec.InvID,
			UnitGUID:  rec.UnitGUID,
			MsgID:     rec.MsgID,
			Text:      rec.Text,
			Class:     rec.Class,
			Context:   rec.Context,
			Level:     rec.Level,
			Area:      rec.Area,
			Addr:      rec.Addr,
			Block:     rec.Block,
			Type:      rec.Type,
			Bit:       rec.Bit,
			InvertBit: rec.InvertBit,
		}
		equipments = append(equipments, equipment)
	}

	return &dto.EquipmentsResponse{
		Equipments: equipments,
	}
}
