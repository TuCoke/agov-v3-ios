package scheduling

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // Linux 精简镜像与 Windows 使用同一份时区数据。
)

type Calendar struct {
	Weekdays      []int    `json:"weekdays,omitempty"`
	ExcludedDates []string `json:"excludedDates,omitempty"`
}
type cronField struct {
	values map[int]bool
	wild   bool
}

func parseField(text string, min, max int) (cronField, error) {
	f := cronField{values: map[int]bool{}, wild: text == "*" || strings.HasPrefix(text, "*/")}
	for _, part := range strings.Split(text, ",") {
		step := 1
		bits := strings.Split(part, "/")
		if len(bits) > 2 {
			return f, ErrConflict
		}
		if len(bits) == 2 {
			v, err := strconv.Atoi(bits[1])
			if err != nil || v < 1 || v > max-min+1 {
				return f, ErrConflict
			}
			step = v
		}
		lo, hi := min, max
		if bits[0] != "*" {
			rangeBits := strings.Split(bits[0], "-")
			if len(rangeBits) > 2 {
				return f, ErrConflict
			}
			v, err := strconv.Atoi(rangeBits[0])
			if err != nil {
				return f, ErrConflict
			}
			lo = v
			hi = v
			if len(rangeBits) == 2 {
				hi, err = strconv.Atoi(rangeBits[1])
				if err != nil {
					return f, ErrConflict
				}
			} else if len(bits) == 2 {
				hi = max
			}
		}
		if lo < min || hi > max || lo > hi {
			return f, ErrConflict
		}
		for value := lo; value <= hi; value += step {
			f.values[value] = true
		}
	}
	return f, nil
}

func parseCron(expression string) ([5]cronField, error) {
	var parsed [5]cronField
	fields := strings.Fields(expression)
	if len(fields) != 5 || len(expression) > 128 {
		return parsed, fmt.Errorf("cron 必须是五段数字表达式：分 时 日 月 周")
	}
	minimums := []int{0, 0, 1, 1, 0}
	maximums := []int{59, 23, 31, 12, 7}
	for i, text := range fields {
		field, err := parseField(text, minimums[i], maximums[i])
		if err != nil {
			return parsed, fmt.Errorf("cron 第 %d 段无效", i+1)
		}
		parsed[i] = field
	}
	if parsed[4].values[7] {
		parsed[4].values[0] = true
	}
	return parsed, nil
}

func (d Definition) ValidateRule() error {
	if d.Cron == "" {
		if d.TimeZone != "" || len(d.Calendar.Weekdays) > 0 || len(d.Calendar.ExcludedDates) > 0 {
			return fmt.Errorf("时区和工作日历需配合 cron 使用")
		}
		return nil
	}
	if d.EverySeconds != 0 {
		return fmt.Errorf("cron 与固定间隔只能选择一种")
	}
	if _, err := parseCron(d.Cron); err != nil {
		return err
	}
	zone := d.TimeZone
	if zone == "" {
		zone = "UTC"
	}
	if _, err := time.LoadLocation(zone); err != nil {
		return fmt.Errorf("时区无效")
	}
	if len(d.Calendar.Weekdays) > 7 || len(d.Calendar.ExcludedDates) > 366 {
		return ErrConflict
	}
	for _, day := range d.Calendar.Weekdays {
		if day < 0 || day > 6 {
			return fmt.Errorf("工作日必须在 0 到 6 之间")
		}
	}
	for _, date := range d.Calendar.ExcludedDates {
		if _, err := time.Parse("2006-01-02", date); err != nil {
			return fmt.Errorf("排除日期无效")
		}
	}
	return nil
}

// Next 在指定时区匹配 cron，按 UTC 分钟推进以正确处理夏令时跳时和重叠时间。
// 不补发错过的动作；不存在五年内的下一次时间时拒绝预约。
func (d Definition) Next(after time.Time) (int64, error) {
	if err := d.ValidateRule(); err != nil {
		return 0, err
	}
	if d.Cron == "" {
		if d.EverySeconds > 0 {
			return after.Add(time.Duration(d.EverySeconds) * time.Second).UnixMilli(), nil
		}
		return 0, nil
	}
	fields, err := parseCron(d.Cron)
	if err != nil {
		return 0, err
	}
	zone := d.TimeZone
	if zone == "" {
		zone = "UTC"
	}
	location, _ := time.LoadLocation(zone)
	weekdays := map[int]bool{}
	for _, day := range d.Calendar.Weekdays {
		weekdays[day] = true
	}
	excluded := map[string]bool{}
	for _, date := range d.Calendar.ExcludedDates {
		excluded[date] = true
	}
	candidate := after.UTC().Truncate(time.Minute).Add(time.Minute)
	end := after.AddDate(5, 0, 0)
	for candidate.Before(end) {
		local := candidate.In(location)
		dayMatch := fields[2].values[local.Day()]
		weekMatch := fields[4].values[int(local.Weekday())]
		matchedDay := dayMatch && weekMatch
		if !fields[2].wild && !fields[4].wild {
			matchedDay = dayMatch || weekMatch
		}
		if fields[0].values[local.Minute()] && fields[1].values[local.Hour()] && fields[3].values[int(local.Month())] && matchedDay && (len(weekdays) == 0 || weekdays[int(local.Weekday())]) && !excluded[local.Format("2006-01-02")] {
			return candidate.UnixMilli(), nil
		}
		candidate = candidate.Add(time.Minute)
	}
	return 0, fmt.Errorf("调度在五年内没有可执行时间")
}
