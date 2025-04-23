package core

import "time"

const (
	DateTimeFormat = "2006-01-02 15:04:05" // YYYY-MM-DD HH:MM:SS
	DateFormat     = "2006-01-02"          // YYYY-MM-DD
	TimeFormat     = "15:04:05"            // HH:MM:SS
)

func ParseDateTime(dateTime string) time.Time {
	if dateTime == "" {
		return time.Time{}
	}
	parsedTime, err := time.Parse(DateTimeFormat, dateTime)
	if err != nil {
		return time.Time{}
	}
	return parsedTime
}

func FormatDateTime(dateTime time.Time) string {
	if dateTime.IsZero() {
		return ""
	}
	return dateTime.Format(DateTimeFormat)
}

func FormatDate(date time.Time) string {
	if date.IsZero() {
		return ""
	}
	return date.Format(DateFormat)
}

func FormatTime(time time.Time) string {
	if time.IsZero() {
		return ""
	}
	return time.Format(TimeFormat)
}

type LocTime struct {
}

func NewLocTime() *LocTime {
	return new(LocTime)
}

func (that *LocTime) Now() time.Time {
	return time.Now()
}

// Файл содержит утилиты для работы с временем без учета временной зоны

func AbsNow() int64 {
	return TimeToAbs(time.Now()).Unix()
}

func TimeToAbs(t time.Time) time.Time {
	const format = "2006-01-02T15:04:05"
	v, _ := time.ParseInLocation(format, t.Format(format), time.UTC)
	return v
}

func AbsToTime(t time.Time) time.Time {
	const format = "2006-01-02T15:04:05"
	v, _ := time.ParseInLocation(format, t.Format(format), time.Local)
	return v
}

func TimestampToAbs(t int64) int64 {
	tt := time.Unix(t, 0).In(time.Local)
	_, offset := tt.Zone()
	return t + int64(offset)
}

func AbsToTimestamp(t int64) int64 {
	tt := time.Unix(t, 0).In(time.Local)
	_, offset := tt.Zone()
	return t - int64(offset)
}

func AbsTimestamp2Time(t int64) time.Time {
	tt := time.Unix(t, 0).In(time.Local)
	_, offset := tt.Zone()
	return tt.Add(-time.Duration(offset) * time.Second)
}

func TimeToAbsTimestamp(t time.Time) int64 {
	return TimeToAbs(t).Unix()
}

type AbsTime struct{}

func NewAbsTime() *AbsTime {
	return new(AbsTime)
}

func (that *AbsTime) Now() time.Time {
	return AbsTimestamp2Time(time.Now().Unix())
}
