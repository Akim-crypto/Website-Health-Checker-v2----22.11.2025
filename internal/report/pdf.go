package report

import (
	"fmt"
	"io"
	"log/slog"

	"github.com/jung-kurt/gofpdf"

	"linkchecker/internal/task"
)

type Generator struct {
	storage task.Storage
	logger  *slog.Logger
}

func NewGenerator(storage task.Storage, logger *slog.Logger) *Generator {
	return &Generator{
		storage: storage,
		logger:  logger.With(slog.String("component", "report_generator")),
	}
}

// Generate пишет PDF-отчёт по списку ID задач в w.
func (g *Generator) Generate(w io.Writer, ids []int64) error {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetTitle("Links Availability Report", false)
	pdf.SetAuthor("LinkChecker Service", false)

	pdf.AddPage()
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(0, 10, "Links Availability Report")
	pdf.Ln(12)

	pdf.SetFont("Arial", "", 12)

	if len(ids) == 0 {
		pdf.Cell(0, 10, "No tasks selected")
		return pdf.Output(w)
	}

	for _, id := range ids {
		t, err := g.storage.GetTask(id)
		if err != nil {
			g.logger.Error("load task failed",
				slog.Int64("task_id", id),
				slog.String("error", err.Error()),
			)
			pdf.SetFont("Arial", "B", 12)
			pdf.Cell(0, 8, fmt.Sprintf("Task %d: error loading task: %v", id, err))
			pdf.Ln(10)
			pdf.SetFont("Arial", "", 12)
			continue
		}

		pdf.SetFont("Arial", "B", 12)
		pdf.Cell(0, 8, fmt.Sprintf("Task %d (status: %s)", t.ID, t.Status))
		pdf.Ln(8)
		pdf.SetFont("Arial", "", 11)

		for _, l := range t.Links {
			line := fmt.Sprintf("* %s -> %s", l.URL, l.Status)
			pdf.Cell(0, 6, line)
			pdf.Ln(6)
		}

		pdf.Ln(6)

		if pdf.GetY() > 260 {
			pdf.AddPage()
		}
	}

	return pdf.Output(w)
}
