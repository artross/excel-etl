package excel

import (
	"fmt"
	"path/filepath"
	"sync"

	"github.com/xuri/excelize/v2"
)

// ExcelRow представляет одну строку Excel файла
type ExcelRow struct {
	Cells  []string // Значения ячеек
	RowNum int      // Номер строки (1-based)
}

// ExcelStreamReader обеспечивает потоковое чтение Excel файлов
type ExcelStreamReader struct {
	file       *excelize.File
	rows       *excelize.Rows
	sheetName  string
	mu         sync.Mutex // Защита от конкурентного доступа
	closed     bool
	currentRow int
}

// NewStreamReader создает новый потоковый ридер
// Параметры:
// - filePath: путь к Excel файлу (.xlsx)
// - sheetName: имя листа для чтения
func NewStreamReader(filePath, sheetName string) (*ExcelStreamReader, error) {
	cleanPath := filepath.Clean(filePath)

	// ✅ АКТУАЛЬНЫЙ СИНТАКСИС ДЛЯ excelize v2.10.0
	f, err := excelize.OpenFile(cleanPath, excelize.Options{
		StreamMode:        true,              // Включаем потоковый режим чтения
		MaxRow:            2000000,           // Максимум 2 млн строк (защита от OOM)
		XMLUnzipSizeLimit: 100 * 1024 * 1024, // 100MB limit for XML nodes
	})
	if err != nil {
		return nil, fmt.Errorf("open excel file: %w", err)
	}

	// Проверяем существование листа
	if !f.HasSheet(sheetName) {
		f.Close()
		return nil, fmt.Errorf("sheet '%s' not found", sheetName)
	}

	rows, err := f.Rows(sheetName)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("get sheet rows: %w", err)
	}

	return &ExcelStreamReader{
		file:       f,
		rows:       rows,
		sheetName:  sheetName,
		currentRow: 0,
	}, nil
}

// ReadBatch читает пакет строк указанного размера
// Возвращает:
// - []*ExcelRow: массив прочитанных строк
// - error: ошибка при чтении или EOF
func (r *ExcelStreamReader) ReadBatch(batchSize int) ([]*ExcelRow, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.closed {
		return nil, fmt.Errorf("stream closed")
	}

	var batch []*ExcelRow
	for i := 0; i < batchSize; i++ {
		if !r.rows.Next() {
			// Достигли конца файла
			if len(batch) == 0 {
				return nil, fmt.Errorf("EOF")
			}
			break
		}

		cols, err := r.rows.Columns()
		if err != nil {
			return nil, fmt.Errorf("read row %d: %w", r.currentRow+1, err)
		}

		r.currentRow++
		batch = append(batch, &ExcelRow{
			Cells:  cols,
			RowNum: r.currentRow,
		})
	}

	return batch, nil
}

// Close закрывает файл и освобождает ресурсы
func (r *ExcelStreamReader) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.closed {
		return nil
	}

	r.closed = true
	var errs []error

	if err := r.rows.Close(); err != nil {
		errs = append(errs, fmt.Errorf("close rows: %w", err))
	}

	if err := r.file.Close(); err != nil {
		errs = append(errs, fmt.Errorf("close file: %w", err))
	}

	return combineErrors(errs)
}

// combineErrors объединяет несколько ошибок в одну
func combineErrors(errs []error) error {
	if len(errs) == 0 {
		return nil
	}
	if len(errs) == 1 {
		return errs[0]
	}

	msg := "multiple errors: "
	for i, err := range errs {
		msg += fmt.Sprintf("[%d]: %v", i+1, err)
		if i < len(errs)-1 {
			msg += "; "
		}
	}
	return fmt.Errorf(msg)
}
