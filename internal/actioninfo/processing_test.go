package actioninfo_test

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"

	"github.com/Yandex-Practicum/tracker/internal/actioninfo"
	"github.com/Yandex-Practicum/tracker/internal/daysteps"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/trainings"
)

// Проверяем обработку смешанного набора через настоящие реализации интерфейса.
func TestInfoContinuesAfterInvalidRecords(t *testing.T) {
	person := personaldata.Personal{Name: "Анна", Weight: 75, Height: 1.75}
	tests := []struct {
		name       string
		parser     actioninfo.DataParser
		dataset    []string
		markers    []string
		errorCount int
	}{
		{
			name:   "тренировки: ошибки разбора и расчёта",
			parser: &trainings.Training{Personal: person},
			dataset: []string{
				"6000,Бег,1h", "bad", "1000,Плавание,1h", "3000,Ходьба,30m",
			},
			markers:    []string{"Тип тренировки: Бег", "Тип тренировки: Ходьба"},
			errorCount: 2,
		},
		{
			name:       "прогулки: ошибка между корректными записями",
			parser:     &daysteps.DaySteps{Personal: person},
			dataset:    []string{"6000,1h", "3000,bad", "1000,30m"},
			markers:    []string{"Количество шагов: 6000.", "Количество шагов: 1000."},
			errorCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := os.CreateTemp(t.TempDir(), "stdout-")
			if err != nil {
				t.Fatal(err)
			}
			oldStdout, oldLogWriter := os.Stdout, log.Writer()
			t.Cleanup(func() {
				os.Stdout = oldStdout
				log.SetOutput(oldLogWriter)
				output.Close()
			})
			var logs bytes.Buffer
			os.Stdout = output
			log.SetOutput(&logs)

			actioninfo.Info(tt.dataset, tt.parser)

			data, err := os.ReadFile(output.Name())
			if err != nil {
				t.Fatal(err)
			}
			report := string(data)
			lastIndex := -1
			for _, marker := range tt.markers {
				index := strings.Index(report, marker)
				if index <= lastIndex || strings.Count(report, marker) != 1 {
					t.Fatalf("нарушен порядок или количество отчётов: %q", report)
				}
				lastIndex = index
			}
			if strings.Count(report, "км.") != len(tt.markers) {
				t.Fatalf("неверное число отчётов: %q", report)
			}
			if got := strings.Count(logs.String(), "\n"); got != tt.errorCount {
				t.Fatalf("получено %d ошибок, ожидалось %d: %s", got, tt.errorCount, logs.String())
			}
		})
	}
}
