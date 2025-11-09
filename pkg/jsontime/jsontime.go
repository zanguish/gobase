package jsontime

import (
	"database/sql/driver"
	"time"
)

type JSONTime time.Time

const TimeFormat = "2006-01-02 15:04:05"

func (t JSONTime) MarshalJSON() ([]byte, error) {
	tTime := time.Time(t)
	if tTime.IsZero() {
		return []byte(`""`), nil
	}
	return []byte(`"` + tTime.Format(TimeFormat) + `"`), nil
}

func (t *JSONTime) UnmarshalJSON(data []byte) error {
	str := string(data)
	if str == `""` || str == "null" {
		return nil
	}
	tTime, err := time.ParseInLocation(`"`+TimeFormat+`"`, str, time.Local)
	if err != nil {
		return err
	}
	*t = JSONTime(tTime)
	return nil
}

func (t JSONTime) Value() (driver.Value, error) {
	if time.Time(t).IsZero() {
		return nil, nil
	}
	return time.Time(t), nil
}

func (t *JSONTime) Scan(value interface{}) error {
	if value == nil {
		*t = JSONTime(time.Time{})
		return nil
	}
	if v, ok := value.(time.Time); ok {
		*t = JSONTime(v)
		return nil
	}
	return nil
}

func (t JSONTime) String() string {
	return time.Time(t).Format(TimeFormat)
}
