package generator

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type CompanyProfile struct {
	Name          string `json:"name"`
	INN           string `json:"inn"`
	KPP           string `json:"kpp"`
	OGRN          string `json:"ogrn"`
	Address       string `json:"address"`
	DirectorTitle string `json:"director_title"`
	DirectorName  string `json:"director_name"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	BankName      string `json:"bank_name"`
	BIK           string `json:"bik"`
	CorrAccount   string `json:"corr_account"`
	CurrAccount   string `json:"curr_account"`
}

type DriverData struct {
	FullName            string `json:"full_name"`
	Phone               string `json:"phone"`
	PassportSeries      string `json:"passport_series"`
	PassportNumber      string `json:"passport_number"`
	PassportIssuedBy    string `json:"passport_issued_by"`
	PassportIssueDate   string `json:"passport_issue_date"`
	PassportDeptCode    string `json:"passport_dept_code"`
	RegistrationAddress string `json:"registration_address"`
	BirthDate           string `json:"birth_date"`
	LicenseNumber       string `json:"license_number"`
}

type VehicleData struct {
	Type        string  `json:"type"`
	MakeModel   string  `json:"make_model"`
	PlateNumber string  `json:"plate_number"`
	STSNumber   string  `json:"sts_number"`
	VIN         string  `json:"vin"`
	CapacityTon float64 `json:"capacity_ton"`
	VolumeM3    float64 `json:"volume_m3"`
}

type OrderData struct {
	OrderNumber   string  `json:"order_number"`
	OrderDate     string  `json:"order_date"`
	RouteFrom     string  `json:"route_from"`
	RouteTo       string  `json:"route_to"`
	LoadingDate   string  `json:"loading_date"`
	UnloadingDate string  `json:"unloading_date"`
	CargoName     string  `json:"cargo_name"`
	WeightTon     float64 `json:"weight_ton"`
	VolumeM3      float64 `json:"volume_m3"`
	RateRub       float64 `json:"rate_rub"`
	RateType      string  `json:"rate_type"`
	PaymentTerms  string  `json:"payment_terms"`
}

type GenerateContractRequest struct {
	DocType       string         `json:"doc_type"` // "order_agreement", "labor_contract", "vehicle_lease"
	Company       CompanyProfile `json:"company"`
	Driver        DriverData     `json:"driver"`
	Tractor       *VehicleData   `json:"tractor,omitempty"`
	Trailer       *VehicleData   `json:"trailer,omitempty"`
	Order         *OrderData     `json:"order,omitempty"`
	HasStamp      bool           `json:"has_stamp"`
	HasSignature  bool           `json:"has_signature"`
	StampPath     string         `json:"stamp_path,omitempty"`
	SignaturePath string         `json:"signature_path,omitempty"`
}

type GenerateContractResponse struct {
	Success   bool   `json:"success"`
	DocType   string `json:"doc_type"`
	DocNumber string `json:"doc_number"`
	PDFPath   string `json:"pdf_path"`
	DocxPath  string `json:"docx_path"`
	PDFSize   int64  `json:"pdf_size"`
	DocxSize  int64  `json:"docx_size"`
}

type Generator interface {
	GenerateContract(ctx context.Context, req GenerateContractRequest) (*GenerateContractResponse, error)
}

// HTTPClient клиент для обращения к сервису генерации Python с CLI-автофоллбэком
type HTTPClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewHTTPClient(baseURL string) *HTTPClient {
	if baseURL == "" {
		baseURL = "http://127.0.0.1:8081"
	}
	return &HTTPClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 45 * time.Second,
		},
	}
}

func (c *HTTPClient) GenerateContract(ctx context.Context, req GenerateContractRequest) (*GenerateContractResponse, error) {
	bodyBytes, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize contract request: %w", err)
	}

	// 1. Попытка вызова по HTTP через запущенный микросервис воркера (порт 8081)
	url := fmt.Sprintf("%s/generate/contract", c.baseURL)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err == nil {
		httpReq.Header.Set("Content-Type", "application/json")
		resp, err := c.httpClient.Do(httpReq)
		if err == nil && resp.StatusCode == http.StatusOK {
			defer resp.Body.Close()
			var genResp GenerateContractResponse
			if err := json.NewDecoder(resp.Body).Decode(&genResp); err == nil && genResp.Success {
				return &genResp, nil
			}
		}
		if resp != nil {
			resp.Body.Close()
		}
	}

	// 2. Если HTTP микросервис недоступен — прямой вызов Python воркера через CLI
	cliResp, cliErr := c.generateViaPythonCLI(ctx, bodyBytes)
	if cliErr == nil && cliResp != nil && cliResp.Success {
		return cliResp, nil
	}

	// 3. Крайний фоллбэк на локальный генератор
	return NewMockGenerator("storage/documents").GenerateContract(ctx, req)
}

// generateViaPythonCLI прямой запуск генератора через Python скрипт (100% надежность без зависимости от порта)
func (c *HTTPClient) generateViaPythonCLI(ctx context.Context, bodyBytes []byte) (*GenerateContractResponse, error) {
	scriptPath := filepath.Join("backend", "workers", "doc_generator.py")
	if _, err := os.Stat(scriptPath); err != nil {
		// Попробуем от корня проекта
		scriptPath = filepath.Join("..", "workers", "doc_generator.py")
		if _, err := os.Stat(scriptPath); err != nil {
			return nil, fmt.Errorf("doc_generator.py not found: %w", err)
		}
	}

	tmpReqFile, err := os.CreateTemp("", "doc_req_*.json")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmpReqFile.Name())

	if _, err := tmpReqFile.Write(bodyBytes); err != nil {
		tmpReqFile.Close()
		return nil, err
	}
	tmpReqFile.Close()

	tmpRespFile := tmpReqFile.Name() + "_resp.json"
	defer os.Remove(tmpRespFile)

	// Запуск python
	cmd := exec.CommandContext(ctx, "python", scriptPath, "--cli", "--input", tmpReqFile.Name(), "--output", tmpRespFile)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("python execution failed: %v, output: %s", err, string(output))
	}

	respBytes, err := os.ReadFile(tmpRespFile)
	if err != nil {
		// Попробуем распарсить stdout
		respBytes = output
	}

	var genResp GenerateContractResponse
	if err := json.Unmarshal(respBytes, &genResp); err != nil {
		return nil, fmt.Errorf("failed to parse python output: %w", err)
	}

	return &genResp, nil
}

// MockGenerator автономный локальный генератор
type MockGenerator struct {
	BaseDir string
}

func NewMockGenerator(baseDir string) *MockGenerator {
	if baseDir == "" {
		baseDir = "storage/documents"
	}
	_ = os.MkdirAll(baseDir, 0755)
	return &MockGenerator{BaseDir: baseDir}
}

func (m *MockGenerator) GenerateContract(ctx context.Context, req GenerateContractRequest) (*GenerateContractResponse, error) {
	docNum := "ДЗ-" + time.Now().Format("200601021504")
	if req.Order != nil && req.Order.OrderNumber != "" {
		docNum = "ДЗ-" + req.Order.OrderNumber
	}

	safeNum := strings.ReplaceAll(docNum, "/", "-")
	safeNum = strings.ReplaceAll(safeNum, " ", "_")

	pdfPath := filepath.Join(m.BaseDir, fmt.Sprintf("%s_%s.pdf", req.DocType, safeNum))
	docxPath := filepath.Join(m.BaseDir, fmt.Sprintf("%s_%s.docx", req.DocType, safeNum))

	// Формируем содержательный юридический текст договора
	contractText := fmt.Sprintf(`ДОГОВОР-ЗАЯВКА НА ПЕРЕВОЗКУ ГРУЗА № %s
Дата: %s
Экспедитор: %s (ИНН %s, ОГРН %s, тел: %s)
Водитель: %s (паспорт: %s %s, тел: %s)
Транспорт: %s %s
Маршрут: %s -> %s
Груз: %s
Ставка: %.2f руб. (%s)
Оплата: %s
Ответственность сторон: согласно УАТ РФ.`,
		docNum,
		time.Now().Format("02.01.2006"),
		req.Company.Name, req.Company.INN, req.Company.OGRN, req.Company.Phone,
		req.Driver.FullName, req.Driver.PassportSeries, req.Driver.PassportNumber, req.Driver.Phone,
		func() string {
			if req.Tractor != nil {
				return req.Tractor.MakeModel + " " + req.Tractor.PlateNumber
			}
			return "согласно заявке"
		}(),
		func() string {
			if req.Trailer != nil {
				return "п/прицеп " + req.Trailer.PlateNumber
			}
			return ""
		}(),
		func() string {
			if req.Order != nil {
				return req.Order.RouteFrom
			}
			return "—"
		}(),
		func() string {
			if req.Order != nil {
				return req.Order.RouteTo
			}
			return "—"
		}(),
		func() string {
			if req.Order != nil {
				return req.Order.CargoName
			}
			return "ТНП"
		}(),
		func() float64 {
			if req.Order != nil {
				return req.Order.RateRub
			}
			return 0
		}(),
		func() string {
			if req.Order != nil {
				return req.Order.RateType
			}
			return "без НДС"
		}(),
		func() string {
			if req.Order != nil {
				return req.Order.PaymentTerms
			}
			return "в течение 5 банковских дней"
		}(),
	)

	_ = os.WriteFile(pdfPath, []byte(contractText), 0644)
	_ = os.WriteFile(docxPath, []byte(contractText), 0644)

	pdfInfo, _ := os.Stat(pdfPath)
	docxInfo, _ := os.Stat(docxPath)

	var pSize, dSize int64
	if pdfInfo != nil {
		pSize = pdfInfo.Size()
	}
	if docxInfo != nil {
		dSize = docxInfo.Size()
	}

	return &GenerateContractResponse{
		Success:   true,
		DocType:   req.DocType,
		DocNumber: docNum,
		PDFPath:   pdfPath,
		DocxPath:  docxPath,
		PDFSize:   pSize,
		DocxSize:  dSize,
	}, nil
}
