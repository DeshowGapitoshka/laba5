package main

import (
	"fmt"
	"log"
	"lr5/parser"
	"lr5/search"
	"os"
	"sort"
	"strconv"
	"time"
)

func main() {
	args := os.Args
	if len(args) == 5 {
		if args[1] == "--method" {
			if args[2] == "naive" {
				in, err := os.ReadFile(args[3])
				if err != nil {
					log.Fatal((err))
					return
				}
				out, err := os.Create(args[4])
				if err != nil {
					log.Fatal((err))
					return
				}
				data, signatures, err := parser.Parser(in)
				if err != nil {
					fmt.Fprint(out, err)
					return
				}
				output := search.NaiveSearch(signatures, data)
				for i := 0; i < len(output); i++ {
					fmt.Fprintf(out, "%d %d\n", output[i].Count, output[i].First)
				}
				defer out.Close()
			} else if args[2] == "ac" {
				in, err := os.ReadFile(args[3])
				if err != nil {
					log.Fatal((err))
					return
				}
				out, err := os.Create(args[4])
				if err != nil {
					log.Fatal((err))
					return
				}
				data, signatures, err := parser.Parser(in)
				if err != nil {
					fmt.Fprint(out, err)
					return
				}
				output := search.ACSearch(signatures, data)
				for i := 0; i < len(output); i++ {
					fmt.Fprintf(out, "%d %d\n", output[i].Count, output[i].First)
				}
				defer out.Close()
			} else if args[2] == "KMP" {
				in, err := os.ReadFile(args[3])
				if err != nil {
					log.Fatal((err))
					return
				}
				out, err := os.Create(args[4])
				if err != nil {
					log.Fatal((err))
					return
				}
				signatures, data := parser.ParserForPovih(in)
				output := search.KMP(data, signatures)
				fmt.Fprintf(out, "%d %d\n", output.Count, output.First)
				defer out.Close()
			}
		} else if args[1] == "--bench" {
			if args[2] != "" && args[3] == "naive/ac" {

				count, err := strconv.Atoi(args[2])
				var timeNaive, timeAC time.Duration
				var timesNaive, timesAC []int

				if err != nil {
					log.Fatal(err)
				}

				in, err := os.ReadFile(args[4])
				if err != nil {
					log.Fatal((err))
					return
				}
				signatures, data, err := parser.Parser(in)
				for i := 0; i < 3; i++ {
					search.NaiveSearch(data, signatures)
					search.ACSearch(data, signatures)
				}

				for i := 0; i < count; i++ {

					start1 := time.Now()
					search.NaiveSearch(data, signatures)
					timeNaive = time.Since(start1)
					timesNaive = append(timesNaive, int(timeNaive))

					start2 := time.Now()
					search.ACSearch(data, signatures)
					timeAC = time.Since(start2)
					timesAC = append(timesAC, int(timeAC))
				}
				timeNaive = mediana(timesNaive)
				timeAC = mediana(timesAC)
				fmt.Printf("Медиана навного поиска: %dмс\nМедиана Ахо-Корасик: %dмс", timeNaive.Milliseconds(), timeAC.Milliseconds())
			} else if args[2] != "" && args[3] == "naive/kmp" {
				count, err := strconv.Atoi(args[2])
				var timeNaive, timeKMP time.Duration
				var timesNaive, timesKMP []int

				if err != nil {
					log.Fatal(err)
				}

				in, err := os.ReadFile(args[4])
				if err != nil {
					log.Fatal((err))
					return
				}
				signatures, data := parser.ParserForPovih(in)
				signaturesN, datas, _ := parser.Parser(in)

				for i := 0; i < 3; i++ {
					search.NaiveSearch(datas, signaturesN)
					search.KMP(data, signatures)
				}

				for i := 0; i < count; i++ {

					start1 := time.Now()
					search.NaiveSearch(datas, signaturesN)
					timeNaive = time.Since(start1)
					timesNaive = append(timesNaive, int(timeNaive))

					start2 := time.Now()
					search.KMP(data, signatures)
					timeKMP = time.Since(start2)
					timesKMP = append(timesKMP, int(timeKMP))
				}
				timeNaive = mediana(timesNaive)
				timeKMP = mediana(timesKMP)
				fmt.Printf("Медиана навного поиска: %dмс\nМедиана Кнута-Морриса-Пратта: %dмс", timeNaive.Milliseconds(), timeKMP.Milliseconds())
			}
		} else {
			log.Printf("Флага %s нет\n", args[1])
			os.Exit(0)
		}
	}
}

func mediana(times []int) time.Duration {
	n := len(times)
	if n == 1 {
		return time.Duration(times[0])
	}
	sort.Ints(times)
	if n%2 == 0 {
		return time.Duration((times[n/2-1] + times[n/2]) / 2)
	} else {
		return time.Duration(times[n/2])
	}
}
