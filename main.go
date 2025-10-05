package main

import (
	"flag"
	"fmt"
	"sync/atomic"
	"time"

	"ip-aggregation/ipagregator/patricia"
	"ip-aggregation/reader"
	"ip-aggregation/writer"
	"log"
	"log/slog"
	"net/netip"
	"os"
	"os/signal"
	"regexp"
)

func main() {
	slog.SetLogLoggerLevel(slog.LevelDebug)
	maxAggregatedLines := 64000
	// Regex 38.0.101.76(12345):  3x(number.) + nWumber + (number)
	ipv4Regex := regexp.MustCompile(`([0-9]{1,3})\.([0-9]{1,3})\.([0-9]{1,3})\.([0-9]{1,3})`)

	if len(os.Args) <= 1 {
		fmt.Printf("Usage: %s <pdf_path>\n", os.Args[0])
		os.Exit(0)
	}

	outPathPtr := flag.String("o", "./subnets.txt", "output file")
	flag.Parse()

	zipPath := flag.Arg(0)

	fmt.Printf("Read from file: %s\n", zipPath)
	fmt.Printf("Result saved in: %s\n", *outPathPtr)
	// os.Exit(0)

	chanCloser, err := reader.ReadLinesChanByPath(zipPath, 40)
	if err != nil {
		log.Fatal(err)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	done := make(chan struct{})

	go func() {
		<-quit
		done <- struct{}{}
	}()

	in := chanCloser.Chan()

	aggregator := patricia.Patricia{}

	counter := atomic.Int64{}
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		lastRes := atomic.Int64{}
		for {
			<-ticker.C
			actual := counter.Load()
			last := lastRes.Swap(actual)
			slog.Info(fmt.Sprintf("Processed logs by last second %d, total %d\n", actual-last, actual))
		}
	}()

	go func() {
		for line := range in {
			// fmt.Println(string(bLine))
			// line := string(bLine)

			ipv4Bytes := ipv4Regex.FindString(line)
			if ipv4Bytes == "" {
				slog.Error("ipv4 not found", "line", line, "regex_result", ipv4Bytes)
				continue
			}

			// fmt.Println(ipv4Bytes)

			ip, err := netip.ParseAddr(ipv4Bytes)
			if err != nil {
				slog.Error("invalid ipv4, skipping", "line", ipv4Bytes, "error", err)
				continue
			}

			// fmt.Println(ip)

			aggregator.Insert(ip)
			counter.Add(1)
		}

		done <- struct{}{}
	}()

	<-done
	chanCloser.Close()

	slog.Info("aggregating to limit...", "limit", maxAggregatedLines)
	aggregator.AggregateToLimit(uint64(maxAggregatedLines))

	// Получаем результат
	slog.Info("getting prefixes...")
	result := make([]netip.Prefix, 0, maxAggregatedLines)
	aggregator.GetPrefixes(&result)

	slog.Info("writing to file...", "file", *outPathPtr)
	err = writer.WriteToFile(*outPathPtr, &result)
	if err != nil {
		slog.Error("write file error", "error", err)
	}

	slog.Info("stopped")
}
