# ccdd — Go dd clone

Learning project implementing GNU `dd` in Go.

## Implemented

- [x] `if=` — input file (default: stdin)
- [x] `of=` — output file (default: stdout)
- [x] `bs=` — block size (sets both ibs & obs)
- [x] `ibs=` — input block size
- [x] `obs=` — output block size
- [x] Size suffix parsing (k, K, M, G)
- [x] Record counting (full/partial in & out)
- [x] Status output to stderr (bytes, time, throughput)

## Todo

- [ ] `count=` — copy only N blocks
- [ ] `seek=` — skip N obs-sized blocks on output
- [ ] `skip=` — skip N ibs-sized blocks on input
- [ ] `conv=` — conversions (lcase, ucase, notrunc, sparse, etc.)
