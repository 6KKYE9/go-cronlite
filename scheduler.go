package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Job 是一个定时任务，用类 cron 的表达式描述触发时间。
type Job struct {
	Name    string
	Spec    string // 形如 "*/5 * * * *" 五段：分 时 日 月 周
	Command string
	Next    time.Time
}

// 把一段 "*" / "*/n" / "a,b" / "a-b" 解析成允许的值集合。
func parseField(field string, min, max int) (map[int]bool, error) {
	allowed := map[int]bool{}
	if field == "*" {
		for i := min; i <= max; i++ {
			allowed[i] = true
		}
		return allowed, nil
	}
	for _, part := range strings.Split(field, ",") {
		if strings.HasPrefix(part, "*/") {
			step, err := strconv.Atoi(part[2:])
			if err != nil || step <= 0 {
				return nil, fmt.Errorf("步长不对: %s", part)
			}
			for i := min; i <= max; i += step {
				allowed[i] = true
			}
			continue
		}
		if strings.Contains(part, "-") {
			bounds := strings.SplitN(part, "-", 2)
			lo, err1 := strconv.Atoi(bounds[0])
			hi, err2 := strconv.Atoi(bounds[1])
			if err1 != nil || err2 != nil || lo > hi {
				return nil, fmt.Errorf("区间不对: %s", part)
			}
			for i := lo; i <= hi; i++ {
				allowed[i] = true
			}
			continue
		}
		v, err := strconv.Atoi(part)
		if err != nil {
			return nil, fmt.Errorf("字段解析失败: %s", part)
		}
		if v < min || v > max {
			return nil, fmt.Errorf("超出范围: %s", part)
		}
		allowed[v] = true
	}
	return allowed, nil
}

// 解析五段 spec。
func parseSpec(spec string) (min, hour, dom, month, dow map[int]bool, err error) {
	parts := strings.Fields(spec)
	if len(parts) != 5 {
		return nil, nil, nil, nil, nil, fmt.Errorf("spec 需要 5 段, 得到 %d 段", len(parts))
	}
	if min, err = parseField(parts[0], 0, 59); err != nil {
		return
	}
	if hour, err = parseField(parts[1], 0, 23); err != nil {
		return
	}
	if dom, err = parseField(parts[2], 1, 31); err != nil {
		return
	}
	if month, err = parseField(parts[3], 1, 12); err != nil {
		return
	}
	if dow, err = parseField(parts[4], 0, 6); err != nil {
		return
	}
	return
}

// 计算从 t 开始的下一个触发时间。
func nextRun(spec string, t time.Time) (time.Time, error) {
	min, hour, dom, month, dow, err := parseSpec(spec)
	if err != nil {
		return time.Time{}, err
	}
	// 从下一分钟开始逐分钟试探，最多试一整年
	cur := t.Truncate(time.Minute).Add(time.Minute)
	limit := cur.AddDate(1, 0, 0)
	for cur.Before(limit) {
		m := int(cur.Month())
		weekday := int(cur.Weekday())
		if !month[m] || !hour[cur.Hour()] || !min[cur.Minute()] {
			cur = cur.Add(time.Minute)
			continue
		}
		// 日和星期是「或」的关系（cron 常见约定）：任一个命中即可
		domOK := dom[cur.Day()]
		dowOK := dow[weekday]
		if domOK || dowOK {
			return cur, nil
		}
		cur = cur.Add(time.Minute)
	}
	return time.Time{}, fmt.Errorf("一年内找不到合适的触发时间")
}

// Scheduler 管理一组任务，按各自的下次触发时间串行执行命令（这里只打印，不真执行）。
type Scheduler struct {
	jobs []Job
}

func (s *Scheduler) Add(name, spec, command string) error {
	if _, _, _, _, _, err := parseSpec(spec); err != nil {
		return err
	}
	s.jobs = append(s.jobs, Job{Name: name, Spec: spec, Command: command})
	return nil
}

// 计算所有任务接下来的一次触发时间（基于 now）。
func (s *Scheduler) ScheduleAll(now time.Time) {
	for i := range s.jobs {
		next, err := nextRun(s.jobs[i].Spec, now)
		if err != nil {
			s.jobs[i].Next = time.Time{}
		} else {
			s.jobs[i].Next = next
		}
	}
}

// Tick 检查到点的任务，返回这一轮应该触发的任务名（由调用方决定怎么执行）。
func (s *Scheduler) Tick(now time.Time) []string {
	var fired []string
	for i := range s.jobs {
		if !s.jobs[i].Next.IsZero() && !now.Before(s.jobs[i].Next) {
			fired = append(fired, s.jobs[i].Name)
			// 排下一次
			next, err := nextRun(s.jobs[i].Spec, s.jobs[i].Next)
			if err != nil {
				s.jobs[i].Next = time.Time{}
			} else {
				s.jobs[i].Next = next
			}
		}
	}
	return fired
}
