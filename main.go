package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	run := flag.String("run", "", "立即按 spec 算下一次触发时间，便于调试：go-cronlite -run '*/5 * * * *'")
	dry := flag.Bool("dry", false, "从配置文件读任务，模拟跑一段时间（不真执行命令）")
	conf := flag.String("conf", "jobs.txt", "任务配置文件，每行: 名字 spec 命令")
	minutes := flag.Int("minutes", 10, "dry 模式模拟多少分钟")
	flag.Parse()

	if *run != "" {
		next, err := nextRun(*run, time.Now())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("下一次触发:", next.Format("2006-01-02 15:04"))
		return
	}

	if *dry {
		s := &Scheduler{}
		if err := loadJobs(s, *conf); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		now := time.Now().Truncate(time.Minute)
		s.ScheduleAll(now)
		fmt.Printf("模拟未来 %d 分钟（从 %s）:\n", *minutes, now.Format("15:04"))
		end := now.Add(time.Duration(*minutes) * time.Minute)
		for !now.After(end) {
			fired := s.Tick(now)
			for _, name := range fired {
				fmt.Printf("  [%s] 触发 %s\n", now.Format("15:04"), name)
			}
			now = now.Add(time.Minute)
		}
		return
	}

	fmt.Println("go-cronlite 轻量定时任务调度")
	fmt.Println("  -run '*/5 * * * *'   看下次触发时间")
	fmt.Println("  -dry -conf jobs.txt  模拟跑一段时间")
	fmt.Println("jobs.txt 每行: 名字 spec 命令")
}

func loadJobs(s *Scheduler, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// 名字 + 5 段 spec + 余下当命令
		fields := strings.SplitN(line, " ", 7)
		if len(fields) < 7 {
			return fmt.Errorf("任务行格式不对: %s", line)
		}
		name := fields[0]
		spec := strings.Join(fields[1:6], " ")
		command := fields[6]
		if err := s.Add(name, spec, command); err != nil {
			return fmt.Errorf("任务 %s: %w", name, err)
		}
	}
	return scanner.Err()
}
