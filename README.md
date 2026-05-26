# ccdd — Go dd clone

Learning project implementing GNU `dd` in Go.

## Implemented

- [x] `if=` — input file (default: stdin)
- [x] `of=` — output file (default: stdout)
- [x] `bs=` — block size (sets both ibs & obs)
- [x] `ibs=` — input block size
- [x] `obs=` — output block size
- [x] Size suffix parsing (k, K, M, G)
- [x] `skip=` — skip N ibs-sized blocks on input
- [x] `seek=` — seek N obs-sized blocks on output
- [x] `count=` — copy only N blocks
- [x] Record counting (full/partial in & out)
- [x] Status output to stderr (bytes, time, throughput)
- [x] Buffer accumulation for `ibs != obs`
- [x] `writeFull` helper (short write safety)

## Todo

- [ ] `iflag=` — input flags (e.g., fullblock, count_bytes, skip_bytes)
- [ ] `oflag=` — output flags (e.g., seek_bytes, append, direct)
- [ ] `conv=` — conversions (lcase, ucase, notrunc, sparse, sync, excl, etc.)
