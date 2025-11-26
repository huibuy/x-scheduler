package tools

import (
	"time"
)

const timeFormat = "2006-01-02 15:04:05"
const timeFormat2 = "Jan 02,2006 at 15:04 pm"

func FormatTimeStA(t int64) string {
	return time.Unix(t, 0).Format("Jan 02,2006 at 15:04 pm")
}

func FormatTimeStB(t int64) string {
	return time.Unix(t, 0).Format("2006-01-02 15:04:05")
}

func FormatTimeStATimezone(t int64, timezone string) string {
	t1, err := fixedTimezone(time.Unix(t, 0), timezone)
	if err == nil {
		return t1.Format(timeFormat)
	}

	return time.Unix(t, 0).Format(timeFormat)
}

func FormatToDestLocationFromTime(t time.Time, timezone string) (time.Time, error) {
	//lc, _ := time.LoadLocation("Asia/Shanghai")
	return fixedTimezone(t, timezone)
}

func fixedTimezone(t time.Time, timezone string) (time.Time, error) {
	var err error
	var loc *time.Location
	zone, offset := time.Now().In(time.Local).Zone()

	if timezone != "" {
		loc, err = time.LoadLocation(timezone)
		if err != nil {
			return time.Time{}, err
		}

		return t.In(loc), err
	}

	loc = time.FixedZone(zone, offset)
	return t.In(loc), err
}

// ParseTimeIntervalDay 获取指定时间范围内的每一天
func ParseTimeIntervalDay(startTime time.Time, endTime time.Time, format string) []string {
	var timeArr []string
	timeArr = append(timeArr, startTime.Format(format))
	for {
		tmpDay := startTime.AddDate(0, 0, 1)
		if tmpDay.Unix() > endTime.Unix() {
			break
		}
		timeArr = append(timeArr, tmpDay.Format(format))
		startTime = tmpDay
	}
	return timeArr
}

// ParseTimeIntervalGetWeeks 获取指定时间区间周维度数据
func ParseTimeIntervalGetWeeks(startTime, endTime time.Time, format string, location *time.Location) map[int]string {
	if startTime.Unix() > endTime.Unix() {
		return nil
	}
	var weeksArr = make(map[int]string, 0)
	t := time.Date(startTime.Year(), startTime.Month(), startTime.Day(), 0, 0, 0, 0, location)
	for {
		week := 0
		firstDay := ""
		wd := t.Weekday()
		if wd == time.Sunday {
			firstDay = t.Format(format)
			t = t.AddDate(0, 0, 7)
			_, week = t.ISOWeek()
		} else {
			firstDay = t.Format(format)
			t = t.AddDate(0, 0, 7-int(wd))
			_, week = t.ISOWeek()
		}
		weeksArr[week] = firstDay
		if t.Unix() > endTime.Unix() {
			break
		}
	}
	return weeksArr
}

// ParseTimeIntervalGetMonths 获取起止时间月份范围
func ParseTimeIntervalGetMonths(startTime, endTime time.Time, format string, location *time.Location) map[int]string {
	if startTime.Unix() > endTime.Unix() {
		return nil
	}
	var monthsArr = make(map[int]string, 0)
	start := time.Date(startTime.Year(), startTime.Month(), 1, 0, 0, 0, 0, location)
	end := time.Date(endTime.Year(), endTime.Month(), 1, 0, 0, 0, 0, location)
	for {
		month := start.Month()
		if start.Unix() >= end.Unix() {
			monthsArr[int(month)] = start.Format(format)
			break
		} else {
			monthsArr[int(month)] = start.Format(format)
			start = start.AddDate(0, 1, 0)
		}
	}

	return monthsArr
}
