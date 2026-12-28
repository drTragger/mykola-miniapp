package ups

import (
	"fmt"
	"os/exec"
	"strings"
)

// Levels, ordered by severity (see severityRank).
const (
	LevelOK      = "ok"
	LevelInfo    = "info"
	LevelWarning = "warning"
	LevelError   = "error"
	LevelOffline = "offline"
)

// Status codes.
const (
	CodeOK             = "ok"
	CodeCharging       = "charging"
	CodeFullOnBattery  = "full_on_battery" // charge complete, load fed from the battery while mains is connected
	CodeAssistNoCharge = "battery_assist"  // mains connected but battery is discharging outside the "full" phase
	CodeOnBattery      = "on_battery"
	CodeBatteryLow     = "battery_low"
	CodeBatteryCrit    = "battery_critical"
	CodeCellLow        = "cell_low"
	CodeCellCrit       = "cell_critical"
	CodeCellImbalance  = "cell_imbalance"
	CodeNoBattery      = "no_battery"
	CodeControllerFail = "controller_fault"
	CodeChargerFail    = "charger_fault"
	CodeBadData        = "bad_data"
	CodeUPSOff         = "ups_off" // controller answers, but battery/charger chips are inactive and all readings are zero

	CodeOffline        = "offline"           // controller does not answer on I2C
	CodeBusUnavailable = "i2c_unavailable"   // /dev/i2c-N missing or not accessible
	CodeTimeout        = "i2c_timeout"       // controller answers too slowly / bus stuck
	CodeNoTools        = "i2c_tools_missing" // i2cget not installed
	CodeReadError      = "read_error"        // anything else
)

const (
	lowBatteryPct  = 15
	critBatteryPct = 7
	cellLowMV      = 3300
	cellCritMV     = 3200
	cellImbalMV    = 200
	cellDeepMV     = 3000 // deep discharge, regardless of power source
	cellHighMV     = 4250 // over-voltage warning
	cellOverMV     = 4300 // over-voltage error
	cellLagWarnMV  = 200  // cell lags behind the average of the others
	cellLagErrMV   = 400
	minPlausibleMV = 500 // below this a "cell" is really not connected
)

type Alert struct {
	Code    string `json:"code"`
	Level   string `json:"level"`
	Message string `json:"message"`
}

type Status struct {
	Code    string  `json:"code"`
	Level   string  `json:"level"`
	Title   string  `json:"title"`
	Message string  `json:"message"`
	Alerts  []Alert `json:"alerts,omitempty"`
}

func severityRank(level string) int {
	switch level {
	case LevelOffline:
		return 4
	case LevelError:
		return 3
	case LevelWarning:
		return 2
	case LevelInfo:
		return 1
	default:
		return 0
	}
}

// classifyReadError maps an I2C read failure to a status code.
func classifyReadError(err error) string {
	if err == nil {
		return CodeReadError
	}

	if _, lookErr := exec.LookPath("i2cget"); lookErr != nil {
		return CodeNoTools
	}

	msg := strings.ToLower(err.Error())

	switch {
	case strings.Contains(msg, "/dev/i2c") &&
		(strings.Contains(msg, "no such file") || strings.Contains(msg, "permission denied")):
		return CodeBusUnavailable
	case strings.Contains(msg, "timeout"):
		return CodeTimeout
	case strings.Contains(msg, "read failed"),
		strings.Contains(msg, "remote i/o"),
		strings.Contains(msg, "input/output"),
		strings.Contains(msg, "no such device"),
		strings.Contains(msg, "write failed"):
		return CodeOffline
	default:
		return CodeReadError
	}
}

// faultStatus is the status shown when the UPS cannot be read at all.
func faultStatus(code string) Status {
	switch code {
	case CodeBusUnavailable:
		return Status{Code: code, Level: LevelError,
			Title:   "Шина I2C недоступна",
			Message: fmt.Sprintf("Не вдалося відкрити шину I2C-%d. Перевірте, що I2C увімкнено (raspi-config) і сервіс має доступ до групи i2c.", upsI2CBus)}
	case CodeNoTools:
		return Status{Code: code, Level: LevelError,
			Title:   "Не встановлено i2c-tools",
			Message: "Для читання UPS потрібна утиліта i2cget (пакет i2c-tools)."}
	case CodeTimeout:
		return Status{Code: code, Level: LevelError,
			Title:   "UPS не встигає відповідати",
			Message: "Контролер UPS відповідає з таймаутом — можливо, завис або шина I2C заблокована. Спробуйте вимкнути й увімкнути UPS."}
	case CodeReadError:
		return Status{Code: code, Level: LevelError,
			Title:   "Помилка читання UPS",
			Message: "Не вдалося прочитати дані UPS. Деталі в журналі сервісу."}
	default:
		return Status{Code: CodeOffline, Level: LevelOffline,
			Title:   "UPS не підʼєднано або вимкнено",
			Message: fmt.Sprintf("Контролер UPS (I2C 0x%s) не відповідає. Схоже, Raspberry Pi живиться напряму, а UPS вимкнено, відʼєднано або не отримує живлення. Дані недоступні.", strings.TrimPrefix(upsI2CAddr, "0x"))}
	}
}

func (s *rawSnapshot) minCellMV() int {
	m := s.Cell1MV
	for _, v := range []int{s.Cell2MV, s.Cell3MV, s.Cell4MV} {
		if v < m {
			m = v
		}
	}
	return m
}

// ComputeStatus derives the user-facing status from a successfully read snapshot.
// Candidates are listed from most to least important; the worst becomes the headline,
// other warnings/errors become alerts.
func (s *rawSnapshot) ComputeStatus() Status {
	if s.IsUPSOff() {
		return upsOffStatus()
	}

	var cands []Status
	add := func(code, level, title, msg string) {
		cands = append(cands, Status{Code: code, Level: level, Title: title, Message: msg})
	}

	vbus := s.VBUSPresent()
	discharging := s.Discharging() && !vbus

	// Implausible readings: the controller answers, but the values are garbage.
	if s.BatteryPercent > 100 || s.BatteryVoltageMV > 20000 {
		add(CodeBadData, LevelWarning, "Дивні дані UPS",
			"Контролер повертає неправдоподібні значення — показники можуть бути невірними.")
	}

	// Battery pack missing / cells disconnected.
	if s.BatteryVoltageMV < 1000 && s.minCellMV() < minPlausibleMV {
		add(CodeNoBattery, LevelError, "Батарею не виявлено",
			"UPS відповідає, але напруга батареї та комірок майже нульова. Перевірте, що акумулятори встановлені й контакти надійні.")
	}

	// Gauge/charger communication.
	if s.HasCommState() {
		if !s.BQ4050OK() {
			add(CodeControllerFail, LevelError, "Контролер батареї не відповідає",
				"Мікросхема обліку заряду (BQ4050) не активна — відсоток заряду та захист комірок можуть працювати некоректно.")
		}
		if vbus && !s.IP2368OK() {
			add(CodeChargerFail, LevelWarning, "Контролер заряду не активний",
				"Мікросхема живлення (IP2368) не активна при наявному зовнішньому живленні — зарядка може не працювати.")
		}
	}

	// Discharge-time conditions only make sense when running off the battery.
	if discharging {
		switch {
		case s.BatteryPercent <= critBatteryPct:
			add(CodeBatteryCrit, LevelError, "Критично низький заряд",
				fmt.Sprintf("Заряд %d%% — система незабаром вимкнеться.", s.BatteryPercent))
		case s.BatteryPercent <= lowBatteryPct:
			add(CodeBatteryLow, LevelWarning, "Низький заряд батареї",
				fmt.Sprintf("Заряд %d%%. Живлення від мережі відсутнє.", s.BatteryPercent))
		}

		if min := s.minCellMV(); min >= minPlausibleMV {
			switch {
			case min <= cellCritMV:
				add(CodeCellCrit, LevelError, "Критично низька напруга комірки",
					fmt.Sprintf("Найслабша комірка — %d мВ. Захист батареї може відключити UPS раніше, ніж покаже відсоток заряду.", min))
			case min <= cellLowMV:
				add(CodeCellLow, LevelWarning, "Низька напруга комірки",
					fmt.Sprintf("Найслабша комірка — %d мВ. UPS може вимкнутись раніше, ніж покаже відсоток заряду.", min))
			}
		}

		eta := s.TimeToDischargeText()
		msg := "Зовнішнє живлення відсутнє."
		if eta != "—" {
			msg += " Залишилось приблизно " + eta + "."
		}
		add(CodeOnBattery, LevelWarning, "Працює від батареї", msg)
	}

	// Pack health, regardless of power source.
	if s.minCellMV() >= minPlausibleMV && s.CellDeltaMV() >= cellImbalMV {
		add(CodeCellImbalance, LevelWarning, "Розбаланс комірок",
			fmt.Sprintf("Різниця між комірками %d мВ. Слабка комірка може відключити UPS раніше, ніж покаже відсоток заряду.", s.CellDeltaMV()))
	}

	// External power is connected but the battery is feeding the load.
	if s.BatteryAssist() {
		if s.FullyCharged() {
			add(CodeFullOnBattery, LevelInfo, "Заряд завершено",
				"Батарея повна, зовнішнє живлення підключене. Навантаження тимчасово живиться від батареї — зарядка підживить її, коли напруга трохи впаде.")
		} else {
			add(CodeAssistNoCharge, LevelWarning, "Батарея розряджається при підключеній зарядці",
				fmt.Sprintf("Зовнішнє живлення є, але батарея віддає %d мА (фаза: %s). Перевірте блок живлення, кабель і розбаланс комірок.",
					-s.BatteryCurrentMA, s.ChargePhase()))
		}
	}

	// Normal states.
	switch {
	case s.Charging():
		add(CodeCharging, LevelInfo, "Заряджається", "Зовнішнє живлення підключено, батарея заряджається.")
	default:
		add(CodeOK, LevelOK, "UPS працює", "Зовнішнє живлення в нормі.")
	}

	best := 0
	for i, c := range cands {
		if severityRank(c.Level) > severityRank(cands[best].Level) {
			best = i
		}
	}

	st := cands[best]
	for i, c := range cands {
		if i == best {
			continue
		}
		if severityRank(c.Level) >= severityRank(LevelWarning) {
			st.Alerts = append(st.Alerts, Alert{Code: c.Code, Level: c.Level, Message: c.Title + ": " + c.Message})
		}
	}

	return st
}

// IsUPSOff reports the "switched off / battery path dead" signature: the on-board MCU answers
// (so I2C works) but the gauge and charger chips are inactive and every reading is zero.
func (s *rawSnapshot) IsUPSOff() bool {
	return s.HasCommState() &&
		s.CommState&0x03 == 0 &&
		s.VBUSVoltageMV == 0 && s.BatteryVoltageMV == 0 &&
		s.Cell1MV == 0 && s.Cell2MV == 0 && s.Cell3MV == 0 && s.Cell4MV == 0
}

func upsOffStatus() Status {
	return Status{
		Code:  CodeUPSOff,
		Level: LevelOffline,
		Title: "UPS вимкнено або не підʼєднано",
		Message: "Плата UPS відповідає, але схеми заряду й обліку батареї не активні, а всі виміри нульові. " +
			"Схоже, UPS вимкнено вимикачем, або Raspberry Pi живиться напряму. Дані батареї недоступні.",
	}
}

// CellStatus is a per-cell health verdict. The UPS exposes no per-cell fault register
// (only voltages), so it is derived from voltage level and deviation from the other cells.
type CellStatus struct {
	Index   int    `json:"index"`
	MV      int    `json:"mv"`
	Level   string `json:"level"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (s *rawSnapshot) CellStatuses() []CellStatus {
	mvs := []int{s.Cell1MV, s.Cell2MV, s.Cell3MV, s.Cell4MV}
	discharging := s.Discharging() && !s.VBUSPresent()

	out := make([]CellStatus, 0, len(mvs))
	for i, mv := range mvs {
		cs := CellStatus{Index: i + 1, MV: mv, Level: LevelOK, Code: "ok", Message: "Норма"}

		// Average of the other cells, to judge how far this one lags.
		sum, n := 0, 0
		for j, other := range mvs {
			if j != i && other >= minPlausibleMV {
				sum += other
				n++
			}
		}
		lag := 0
		if n > 0 {
			lag = sum/n - mv
		}

		switch {
		case mv < minPlausibleMV:
			cs.Level, cs.Code = LevelError, "missing"
			cs.Message = "Комірку не виявлено (напруга ≈ 0). Перевірте, що акумулятор встановлено й контакти надійні."
		case mv <= cellDeepMV:
			cs.Level, cs.Code = LevelError, "deep_discharge"
			cs.Message = fmt.Sprintf("Глибокий розряд (%d мВ) — комірку можна пошкодити, не залишайте її розрядженою.", mv)
		case mv >= cellOverMV:
			cs.Level, cs.Code = LevelError, "overvoltage"
			cs.Message = fmt.Sprintf("Перенапруга (%d мВ) — небезпечно для комірки.", mv)
		case discharging && mv <= cellCritMV:
			cs.Level, cs.Code = LevelError, "critical_low"
			cs.Message = fmt.Sprintf("Дуже низька напруга під навантаженням (%d мВ) — захист може відключити UPS.", mv)
		case lag >= cellLagErrMV:
			cs.Level, cs.Code = LevelError, "weak"
			cs.Message = fmt.Sprintf("Відстає від решти на %d мВ — слабка або розбалансована комірка, ймовірно потребує заміни.", lag)
		case mv >= cellHighMV:
			cs.Level, cs.Code = LevelWarning, "high"
			cs.Message = fmt.Sprintf("Висока напруга (%d мВ) — близько до межі заряду.", mv)
		case discharging && mv <= cellLowMV:
			cs.Level, cs.Code = LevelWarning, "low"
			cs.Message = fmt.Sprintf("Низька напруга під навантаженням (%d мВ).", mv)
		case lag >= cellLagWarnMV:
			cs.Level, cs.Code = LevelWarning, "lagging"
			cs.Message = fmt.Sprintf("Відстає від решти на %d мВ — розбаланс.", lag)
		}

		out = append(out, cs)
	}

	return out
}
