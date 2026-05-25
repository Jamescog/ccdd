package main

import (
	"fmt"
	"math"
	"os"
	"strings"
	"time"
)

type Args struct {
	InPutFile       string
	OutPutFile      string
	BlockSize       int
	InputBlockSize  int
	OutputBlockSize int
}

func parseSize(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	if err != nil || n == 0 {
		return 0, fmt.Errorf("invalid size: %q", s)
	}
	if strings.HasSuffix(s, "k") || strings.HasSuffix(s, "K") {
		n *= 1024
	} else if strings.HasSuffix(s, "M") {
		n *= 1024 * 1024
	} else if strings.HasSuffix(s, "G") {
		n *= 1024 * 1024 * 1024
	}
	return n, fmt.Errorf("invalid suffix: %q", s)
}

func ParseArgs() Args {
	args := Args{
		InPutFile:       os.Stdin.Name(),
		OutPutFile:      os.Stdout.Name(),
		BlockSize:       512,
		InputBlockSize:  512,
		OutputBlockSize: 512,
	}
	cmdargs := os.Args[1:]
	for _, arg := range cmdargs {
		s := strings.Split(arg, "=")
		if len(s) == 2 {
			flag, value := s[0], s[1]
			switch flag {
			case "if":
				args.InPutFile = value
			case "of":
				args.OutPutFile = value
			case "bs":
				size, err := parseSize(value)
				if err != nil {
					fmt.Fprintf(os.Stderr, "invalid number: %q\n", value)
					os.Exit(1)
				}
				args.BlockSize = size
				args.InputBlockSize = size
				args.OutputBlockSize = size
			case "ibs":
				size, err := parseSize(value)
				if err != nil {
					fmt.Fprintf(os.Stderr, "invalid number: %q\n", value)
					os.Exit(1)
				}
				args.InputBlockSize = size
			case "obs":
				size, err := parseSize(value)
				if err != nil {
					fmt.Fprintf(os.Stderr, "invalid number: %q\n", value)
					os.Exit(1)
				}
				args.OutputBlockSize = size
			}
		}
	}
	return args
}

func openFiles(args Args) (*os.File, *os.File) {
	var inFile, outFile *os.File
	var err error

	if args.InPutFile == "/dev/stdin" {
		inFile = os.Stdin
	} else {
		inFile, err = os.Open(args.InPutFile)
		if err != nil {
			panic(err)
		}
	}

	if args.OutPutFile == "/dev/stdout" {
		outFile = os.Stdout
	} else {
		outFile, err = os.Create(args.OutPutFile)
		if err != nil {
			panic(err)
		}
	}

	return inFile, outFile
}

func CCDD(args Args) {
	start := time.Now()
	var sum_byte int64
	var fullIn, partialIn int64
	var fullOut, partialOut int64
	var have int

	buf := make([]byte, args.InputBlockSize+args.OutputBlockSize)
	inFile, outFile := openFiles(args)
	defer inFile.Close()

	for {
		n, err := inFile.Read(buf[have : have+args.InputBlockSize])
		have += n

		if n == args.InputBlockSize {
			fullIn++
		} else if n > 0 {
			partialIn++
		}

		for have >= args.OutputBlockSize {
			outFile.Write(buf[:args.OutputBlockSize])
			sum_byte += int64(args.OutputBlockSize)
			copy(buf, buf[args.OutputBlockSize:have])
			have -= args.OutputBlockSize
			fullOut++
		}

		if err != nil {
			if have > 0 {
				outFile.Write(buf[:have])
				sum_byte += int64(have)
				partialOut++
			}
			break
		}
	}

	elapsed := time.Since(start).Seconds()
	fmt.Fprintf(os.Stderr, "%d+%d records in\n", fullIn, partialIn)
	fmt.Fprintf(os.Stderr, "%d+%d records out\n", fullOut, partialOut)
	fmt.Fprintf(os.Stderr, "%d bytes copied, %.9f s, %v\n", sum_byte, elapsed,
		CalculateBytesPersec(sum_byte, elapsed))
}

func FormatBytesPrecision(bytes uint64, precision int) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}

	size := float64(bytes)
	units := []string{"B", "kB", "MB", "GB", "TB", "PB", "EB"}

	exp := int(math.Log(size) / math.Log(unit))
	if exp >= len(units) {
		exp = len(units) - 1
	}

	value := size / math.Pow(unit, float64(exp))
	format := fmt.Sprintf("%%.%df %%s", precision)
	return fmt.Sprintf(format, value, units[exp])
}
func CalculateBytesPersec(bc int64, elapsed float64) string {
	bytesPerSecond := float64(bc) / elapsed
	return fmt.Sprintf("%v/s", FormatBytesPrecision(uint64(bytesPerSecond), 1))
}
