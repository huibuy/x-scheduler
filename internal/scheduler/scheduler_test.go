package scheduler

import (
	"fmt"
	"github.com/gorhill/cronexpr"
	"strings"
	"testing"
	"time"
	"x-scheduler/internal/tools"
)

func TestParseExpr(t *testing.T) {

	//cron.New(cron.WithSeconds()) // 秒、分、时、天、月、周第几天0-6周天是0、年
	nextTime, err := cronexpr.Parse("0 0 13 * * * *")
	if err != nil {
		t.Fatal(err)
	}

	t2 := nextTime.Next(time.Now())

	t3, _ := tools.FormatToDestLocationFromTime(t2, "Asia/Shanghai")

	//t2 := nextTime.Next(t3)

	fmt.Println("t2:", t2, " t3:", t3)

	//t1, _ := tools.FormatToDestLocationFromTime(t2, "UTC") // Asia/Shanghai
	//
	//fmt.Println(t1, "aaaaaaaa:", t1.Add(-time.Hour*8), " bbb", time.Now().Location().String())
	//
	//fmt.Println(t2, " = ", t1, time.Now())
	//
	//t5 := time.Date(, 2, 11, 10, 03, 00, 00, time.UTC)
	//
	//// Calling Location method
	//loc := t5.Location()
	//fmt.Println(loc)
	//t3 := time.Now()
	////tt := time.Date(t3.Year(), t3.Month(), t3.Day(), t3.Hour(), t3.Minute(), t3.Second(), t3.Nanosecond(), lc)
	//t2 := nextTime.Next(t3)
	//
	////fmt.Println(t2.Format("2006-01-02 15:04:05"))
	//
	//t4, _ := time.ParseInLocation("2006-01-02 15:04:05", t2.Format("2006-01-02 15:04:05"), lc)
	//
	//fmt.Println(nextTime.Next(time.Now()).Unix(), " t3:", t4.Unix(), t2)
}

func getTime(value string) time.Time {
	if value == "" {
		return time.Time{}
	}

	var location = time.Local
	if strings.HasPrefix(value, "TZ=") {
		parts := strings.Fields(value)
		loc, err := time.LoadLocation(parts[0][len("TZ="):])
		if err != nil {
			panic("could not parse location:" + err.Error())
		}
		location = loc
		value = parts[1]
	}

	var layouts = []string{
		"Mon Jan 2 15:04 2006",
		"Mon Jan 2 15:04:05 2006",
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, value, location); err == nil {
			return t
		}
	}
	if t, err := time.ParseInLocation("2006-01-02T15:04:05-0700", value, location); err == nil {
		return t
	}
	panic("could not parse time value " + value)
}

func TestExprVerify(t *testing.T) {
	//expr := "* * * * * * 1/2023"

}
