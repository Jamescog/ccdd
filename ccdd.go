package main

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

type Args struct {
	InPutFile       string
	OutPutFile      string
	BlockSize       int64
	InputBlockSize  int64
	OutputBlockSize int64
	Skip            int64
	Seek            int64
	Count           int64
}

func parseSize(s string) (int64, error) {
	n := 1
	last := s[len(s)-1]
	if last >= '0' && last <= '9' {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return 0, err
		}
		return n, nil
	}
	switch last {
	case 'k', 'K':
		n = 1024
	case 'M':
		n = 1024 * 1024
	case 'G':
		n = 1024 * 1024 * 1024
	default:
		return 0, fmt.Errorf("invalid suffix: %q", s)
	}
	value, err := strconv.ParseInt(s[:len(s)-1], 10, 64)
	if err != nil {
		return 0, err
	}
	return value * int64(n), nil
}

func ParseArgs() Args {
	args := Args{
		InPutFile:       os.Stdin.Name(),
		OutPutFile:      os.Stdout.Name(),
		BlockSize:       512,
		InputBlockSize:  512,
		OutputBlockSize: 512,
		Skip:            0,
		Seek:            0,
		Count:           -1,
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
			case "skip":
				n, err := strconv.ParseInt(value, 10, 64)
				if err != nil {
					fmt.Fprintf(os.Stderr, "invalid number: %q\n", value)
					os.Exit(1)
				}
				args.Skip = n
			case "seek":
				n, err := strconv.ParseInt(value, 10, 64)
				if err != nil {
					fmt.Fprintf(os.Stderr, "invalid number: %q\n", value)
					os.Exit(1)
				}
				args.Seek = n
			case "count":
				n, err := strconv.ParseInt(value, 10, 64)
				if err != nil {
					fmt.Fprintf(os.Stderr, "invalid number: %q\n", value)
					os.Exit(1)
				}
				args.Count = n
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

func writeFull(w io.Writer, p []byte) (int, error) {
	networkWritten := 0
	for networkWritten < len(p) {
		n, err := w.Write(p[networkWritten:])
		networkWritten += n
		if err != nil {
			return networkWritten, err
		}
	}
	return networkWritten, nil
}

func CCDD(args Args) {
	start := time.Now()
	var sum_byte int64
	var fullIn, partialIn int64
	var fullOut, partialOut int64
	var blocksCopied int64

	inFile, outFile := openFiles(args)
	defer inFile.Close()
	defer outFile.Close()

	if args.Skip > 0 {
		skipOffset := args.Skip * args.InputBlockSize
		_, err := inFile.Seek(skipOffset, io.SeekStart)
		if err != nil {
			discardBuf := make([]byte, args.InputBlockSize)
			var skippedBytes int64

			for skippedBytes < skipOffset {
				toRead := int64(args.InputBlockSize)
				if skipOffset-skippedBytes < toRead {
					toRead = skipOffset - skippedBytes
				}

				n, readErr := io.ReadFull(inFile, discardBuf[:toRead])
				skippedBytes += int64(n)

				if readErr != nil {
					if readErr == io.EOF || readErr == io.ErrUnexpectedEOF {
						fmt.Fprintf(os.Stderr, "dd: reached end of input while skipping\n")
					} else {
						fmt.Fprintf(os.Stderr, "dd: error reading during skip: %v\n", readErr)
					}
					break
				}
			}
		}
	}

	if args.Seek > 0 {
		seekOffset := args.Seek * args.OutputBlockSize
		if _, err := outFile.Seek(seekOffset, io.SeekStart); err != nil {
			fmt.Fprintf(os.Stderr, "dd: seek failed on output: %v\n", err)
			os.Exit(1)
		}
	}

	readBuf := make([]byte, args.InputBlockSize)
	writeBuf := new(bytes.Buffer)

	outChunk := make([]byte, args.OutputBlockSize)
loop:
	for {
		if args.Count != -1 && blocksCopied >= args.Count {
			break
		}

		n, err := io.ReadFull(inFile, readBuf)
		if err != nil {
			if n > 0 {
				writeBuf.Write(readBuf[:n])
				partialIn++
			}
			if writeBuf.Len() > 0 {
				flushBytes, flushErr := writeFull(outFile, writeBuf.Bytes())
				if flushErr != nil {
					fmt.Fprintf(os.Stderr, "dd: write error: %v\n", flushErr)
				}
				sum_byte += int64(flushBytes)
				partialOut++
			}
			break
		}

		if int64(n) == args.InputBlockSize {
			fullIn++
		}

		writeBuf.Write(readBuf[:n])

		for int64(writeBuf.Len()) >= args.OutputBlockSize {
			readFromBuffer, _ := writeBuf.Read(outChunk)

			wn, err := writeFull(outFile, outChunk[:readFromBuffer])
			if err != nil {
				fmt.Fprintf(os.Stderr, "dd: write error: %v\n", err)
				break loop
			}

			sum_byte += int64(wn)
			fullOut++
		}

		blocksCopied++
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
