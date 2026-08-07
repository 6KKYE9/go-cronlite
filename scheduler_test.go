package main

import (
	"testing"
	"time"
)

func TestParseFieldStar(t *testing.T) {
	m, err := parseField("*", 0, 59)
	if err != nil {
		t.Fatal(err)
	}
	if len(m) != 60 {
		t.Errorf("通配应得到 60 个值, 得到 %d", len(m))
	}
}

func TestParseFieldStep(t *testing.T) {
	m, err := parseField("*/15", 0, 59)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []int{0, 15, 30, 45} {
		if !m[v] {
			t.Errorf("*/15 应包含 %d", v)
		}
	}
	if m[1] {
		t.Error("*/15 不应包含 1")
	}
}

func TestParseFieldListRange(t *testing.T) {
	m, err := parseField("1-3,5", 0, 59)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range []int{1, 2, 3, 5} {
		if !m[v] {
			t.Errorf("应含 %d", v)
		}
	}
}

func TestParseFieldRange(t *testing.T) {
	m, err := parseField("10-12", 0, 59)
	if err != nil {
		t.Fatal(err)
	}
	if len(m) != 3 || !m[10] || !m[11] || !m[12] {
		t.Errorf("区间 10-12 解析不对: %v", m)
	}
}

func TestNextRunEvery5(t *testing.T) {
	now := time.Date(2026, 8, 8, 10, 3, 0, 0, time.Local)
	next, err := nextRun("*/5 * * * *", now)
	if err != nil {
		t.Fatal(err)
	}
	if next.Hour() != 10 || next.Minute() != 5 {
		t.Errorf("每 5 分钟应从 10:05 触发, 得到 %s", next.Format("15:04"))
	}
}

func TestNextRunSpecificTime(t *testing.T) {
	now := time.Date(2026, 8, 8, 9, 0, 0, 0, time.Local)
	next, err := nextRun("0 12 * * *", now)
	if err != nil {
		t.Fatal(err)
	}
	if next.Hour() != 12 || next.Minute() != 0 {
		t.Errorf("每天 12:00 应得到 12:00, 得到 %s", next.Format("15:04"))
	}
}

func TestSchedulerTick(t *testing.T) {
	s := &Scheduler{}
	s.Add("t", "*/5 * * * *", "echo hi")
	now := time.Date(2026, 8, 8, 10, 0, 0, 0, time.Local)
	s.ScheduleAll(now)
	// 10:00 的下一触发是 10:05
	fired := s.Tick(time.Date(2026, 8, 8, 10, 5, 0, 0, time.Local))
	if len(fired) != 1 || fired[0] != "t" {
		t.Errorf("10:05 应触发 t, 得到 %v", fired)
	}
	// 触发后应自动排到 10:10
	if s.jobs[0].Next.Minute() != 10 {
		t.Errorf("下次应为 10:10, 得到 %s", s.jobs[0].Next.Format("15:04"))
	}
}

func TestAddBadSpec(t *testing.T) {
	s := &Scheduler{}
	if err := s.Add("x", "bad spec", "cmd"); err == nil {
		t.Error("非法 spec 应报错")
	}
}
