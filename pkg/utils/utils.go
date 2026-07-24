package utils

import (
	"fmt"
	"strings"
	"time"
)

func TimeFormat(t time.Time) string {
	months := []string{"01", "02", "03", "04", "05", "06", "07", "08", "09", "10", "11", "12"}
	weekdays := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}

	chineseFormat := fmt.Sprintf("%d/%s/%d %s %02d:%02d:%02d",
		t.Year(),
		months[t.Month()-1],
		t.Day(),
		weekdays[t.Weekday()],
		t.Hour(),
		t.Minute(),
		t.Second())

	return chineseFormat
}

func MonthToInt(m time.Month) int {
	// Map month to integer representation
	monthMap := map[time.Month]int{
		time.January:   1,
		time.February:  2,
		time.March:     3,
		time.April:     4,
		time.May:       5,
		time.June:      6,
		time.July:      7,
		time.August:    8,
		time.September: 9,
		time.October:   10,
		time.November:  11,
		time.December:  12,
	}

	// Retrieve integer representation from the map
	if val, ok := monthMap[m]; ok {
		return val
	}

	panic("Invalid month")
}

func IsVaildateDate(y, m, d int) bool {
	// check year
	if y < 1 || y > 9999 {
		return false
	}

	// check month
	if m < 1 || m > 12 {
		return false
	}

	// check day
	if d < 1 || d > 31 {
		return false
	}

	// check day in month
	if d > 30 && (m == 4 || m == 6 || m == 9 || m == 11) {
		return false
	}

	if m == 2 {
		if y%400 == 0 || (y%4 == 0 && y%100 != 0) {
			if d > 29 {
				return false
			}
		} else {
			if d > 28 {
				return false
			}
		}
	}

	return true
}

func HasFullWidth(s string) bool {
	for _, r := range s {
		// 全形英文與數字範圍：U+FF01 到 U+FF5E
		// 全形空白：U+3000
		if (r >= 0xFF01 && r <= 0xFF5E) || r == 0x3000 {
			return true
		}
	}
	return false
}

// ToHalfWidth 將全形英文、數字與空白轉為半形
func ToHalfWidth(s string) string {
	var sb strings.Builder
	sb.Grow(len(s))

	for _, r := range s {
		if r >= 0xFF01 && r <= 0xFF5E {
			// 全形字元（不包含空白）轉半形
			sb.WriteRune(r - 0xFEE0)
		} else if r == 0x3000 {
			// 全形空白轉半形空白
			sb.WriteRune(0x0020)
		} else {
			// 其他字元維持原樣
			sb.WriteRune(r)
		}
	}
	return sb.String()
}
