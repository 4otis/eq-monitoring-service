package cases

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"time"

	"github.com/4otis/eq-parsing-service/internal/entity"
	"github.com/4otis/eq-parsing-service/internal/port/repo"
	"github.com/go-pdf/fpdf"
	"go.uber.org/zap"
)

const (
	unicodeFontFamily   = "DejaVu"
	unicodeFontPath     = "assets/fonts/DejaVuSansMono.ttf"
	unicodeFontPathBold = "assets/fonts/DejaVuSansMono-Bold.ttf"
)

type ReportUseCase interface {
	MakeReports(ctx context.Context, guids []string) error
	CompilePDFByGUID(ctx context.Context, guid string) error
	CompilePDFWithErr(ctx context.Context, filename, errMsg string) error
}

type ReportUseCaseImpl struct {
	equipmentRepo repo.EquipmentRepo
	logger        *zap.Logger
	pdfOutputDir  string
}

func NewReportUseCase(equipmentRepo repo.EquipmentRepo, logger *zap.Logger, outputDir string) *ReportUseCaseImpl {
	return &ReportUseCaseImpl{
		equipmentRepo: equipmentRepo,
		logger:        logger,
		pdfOutputDir:  outputDir,
	}
}

func (uc *ReportUseCaseImpl) MakeReports(ctx context.Context, guids []string) error {
	for _, guid := range guids {
		if err := uc.CompilePDFByGUID(ctx, guid); err != nil {
			uc.logger.Error("failed to compile PDF for GUID", zap.String("guid", guid), zap.Error(err))
		}
	}
	return nil
}

func (uc *ReportUseCaseImpl) CompilePDFByGUID(ctx context.Context, guid string) error {
	records, err := uc.equipmentRepo.ReadByGUID(ctx, guid)
	if err != nil {
		return fmt.Errorf("read by GUID: %w", err)
	}

	filePath, err := uc.generateEquipmentReport(guid, records)
	if err != nil {
		return fmt.Errorf("generate PDF: %w", err)
	}

	uc.logger.Info("PDF report generated", zap.String("guid", guid), zap.String("path", filePath))
	return nil
}

func (uc *ReportUseCaseImpl) generateEquipmentReport(guid string, records []*entity.EquipmentRecord) (string, error) {
	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.AddUTF8Font(unicodeFontFamily, "", unicodeFontPath)
	pdf.AddUTF8Font(unicodeFontFamily, "B", unicodeFontPathBold)
	pdf.SetFont(unicodeFontFamily, "", 10)

	pdf.AddPage()
	// Заголовок
	pdf.SetFont(unicodeFontFamily, "B", 14)
	pdf.Cell(0, 10, "Equipment Report")
	pdf.Ln(10)
	pdf.SetFont(unicodeFontFamily, "", 10)
	pdf.Cell(0, 6, "GUID: "+guid)
	pdf.Ln(6)
	pdf.Cell(0, 6, "Generated: "+time.Now().Format("2006-01-02 15:04:05"))
	pdf.Ln(10)

	// Таблица
	headers := []string{"N", "MQTT", "InvID", "UnitGUID", "MsgID", "Text", "Context", "Class", "Level", "Area", "Addr", "Block", "Type", "Bit", "InvertBit"}
	colWidths := []float64{5, 20, 25, 30, 20, 30, 20, 15, 10, 20, 20, 15, 15, 10, 15}

	left, _, _, _ := pdf.GetMargins()

	// Заголовки таблицы
	pdf.SetFont(unicodeFontFamily, "B", 8)
	for i, header := range headers {
		pdf.CellFormat(colWidths[i], 7, header, "1", 0, "C", false, 0, "")
	}
	pdf.Ln(-1)

	// Данные
	pdf.SetFont(unicodeFontFamily, "", 7)
	lineHeight := 4.0

	for _, rec := range records {
		row := []string{
			strconv.Itoa(rec.N),
			rec.MQTT,
			rec.InvID,
			rec.UnitGUID,
			rec.MsgID,
			rec.Text,
			rec.Context,
			rec.Class,
			strconv.Itoa(rec.Level),
			rec.Area,
			rec.Addr,
			rec.Block,
			rec.Type,
			strconv.Itoa(rec.Bit),
			strconv.FormatBool(rec.InvertBit),
		}

		// Вычисляем максимальную высоту строки (чтобы все ячейки были одной высоты)
		maxHeight := 0.0
		for i, cell := range row {
			lines := pdf.SplitLines([]byte(cell), colWidths[i])
			height := float64(len(lines)) * lineHeight
			if height > maxHeight {
				maxHeight = height
			}
		}
		if maxHeight == 0 {
			maxHeight = lineHeight
		}

		x := left
		y := pdf.GetY()

		for i, cell := range row {
			// Рисуем рамку ячейки
			pdf.Rect(x, y, colWidths[i], maxHeight, "D")

			// Выводим текст (MultiCell сам разобьёт на строки)
			pdf.SetXY(x, y)
			pdf.MultiCell(colWidths[i], lineHeight, cell, "", "L", false)

			// Восстанавливаем Y для следующей колонки
			pdf.SetY(y)
			x += colWidths[i]
			pdf.SetX(x)
		}

		// Переход к следующей строке таблицы
		pdf.SetY(y + maxHeight)
		pdf.SetX(left)
	}

	fileName := fmt.Sprintf("report_%s_%d.pdf", guid, time.Now().Unix())
	filePath := filepath.Join(uc.pdfOutputDir, fileName)
	if err := pdf.OutputFileAndClose(filePath); err != nil {
		return "", err
	}
	return filePath, nil
}

func (uc *ReportUseCaseImpl) CompilePDFWithErr(ctx context.Context, filename, errMsg string) error {
	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.AddUTF8Font(unicodeFontFamily, "", unicodeFontPath)
	pdf.AddUTF8Font(unicodeFontFamily, "B", unicodeFontPathBold)
	pdf.SetFont(unicodeFontFamily, "B", 14)

	pdf.AddPage()
	// Заголовок
	pdf.Cell(190, 10, "Error Report")
	pdf.Ln(12)
	pdf.SetFont(unicodeFontFamily, "", 12)
	pdf.MultiCell(190, 6, "An error occurred during processing:\n"+errMsg, "", "L", false)

	fileName := fmt.Sprintf("error_%s_%d.pdf", filename, time.Now().Unix())
	filePath := filepath.Join(uc.pdfOutputDir, fileName)
	err := pdf.OutputFileAndClose(filePath)
	if err != nil {
		return fmt.Errorf("save error PDF: %w", err)
	}

	uc.logger.Info("Error PDF report generated", zap.String("path", filePath))
	return nil
}
