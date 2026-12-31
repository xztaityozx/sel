package column

import (
	"fmt"

	"github.com/xztaityozx/sel/internal/iterator"
	"github.com/xztaityozx/sel/internal/output"
)

// RangeSelector はカラムの範囲選択するやつ
type RangeSelector struct {
	start     int
	step      int
	stop      int
	isInfStop bool
}

func NewRangeSelector(start, step, stop int, isInfStop bool) RangeSelector {
	return RangeSelector{start: start, step: step, stop: stop, isInfStop: isInfStop}
}

func (r RangeSelector) Select(w *output.Writer, iter iterator.Columns) error {
	columns := iter.ToArray()
	m := len(columns)

	start, stop, step := r.normalizeRange(m)

	// 4:4 のように単一列を指定した場合だけ、範囲外をエラーにする。
	if !r.isInfStop && r.start == r.stop {
		if start > m || start < 1 {
			return fmt.Errorf("index %d: %w", start, iterator.ErrIndexOutOfRange)
		}
		return w.Write(columns[start-1])
	}

	// 2:-1 や -1:2:-1 のように、行が短いために始点と終点が逆転したら空範囲になる。
	// 5:1 のような指定や、長い行で逆転する -1:1 は引き続きエラーにする。
	if step > 0 {
		if start > stop {
			if r.isInfStop || (r.start >= 0 && r.stop < 0) {
				return nil
			}
			return fmt.Errorf("step must be less than 0(start:step:stop=%d:%d:%d)", start, step, stop)
		}
		return r.selectForward(w, columns, start, min(stop, m), step)
	}

	if start < stop {
		if r.start < 0 && r.stop > 0 {
			return nil
		}
		return fmt.Errorf("step must be bigger than 0(start:step:stop=%d:%d:%d)", start, step, stop)
	}
	return r.selectBackward(w, columns, start, stop, step)
}

// normalizeRange は範囲パラメータを正規化する
func (r RangeSelector) normalizeRange(m int) (start, stop, step int) {
	start = r.start
	if start < 0 {
		start = m + start + 1
	}

	stop = r.stop
	if r.isInfStop {
		stop = m
	}
	if stop < 0 {
		stop = m + stop + 1
	}

	return start, stop, r.step
}

// selectForward は正の step で選択する
func (r RangeSelector) selectForward(w *output.Writer, columns [][]byte, start, stop, step int) error {
	// 負の始点が行の先頭を越えた場合は、刻みを保って最初の有効な列まで進める。
	// 行全体を表すのは明示的な 0 だけ。
	if r.start < 0 && start < 1 {
		start = 1 + (start-1)%step
		if start < 1 {
			start += step
		}
	}
	for i := start; i <= stop; i += step {
		if i == 0 {
			// i == 0 は index 0 (行全体) の指定。空行では columns が0個になりうるが、
			// $0 は「カラムが0個」ではなく「空文字列のカラムが1個」として書く(WriteLine 参照)
			if err := w.WriteLine(columns); err != nil {
				return err
			}
		} else {
			if err := w.Write(columns[i-1]); err != nil {
				return err
			}
		}
		// i += step がオーバーフローする前に終端を判定する。
		if stop-i < step {
			break
		}
	}
	return nil
}

// selectBackward は負の step で選択する
func (r RangeSelector) selectBackward(w *output.Writer, columns [][]byte, start, stop, step int) error {
	if start > len(columns) {
		start = len(columns) + (start-len(columns))%step
		if start > len(columns) {
			start += step
		}
	}
	if r.stop < 0 {
		stop = max(stop, 1)
	}
	for i := start; i >= stop; i += step {
		if i == 0 {
			// i == 0 は index 0 (行全体) の指定。空行では columns が0個になりうるが、
			// $0 は「カラムが0個」ではなく「空文字列のカラムが1個」として書く(WriteLine 参照)
			if err := w.WriteLine(columns); err != nil {
				return err
			}
		} else {
			if err := w.Write(columns[i-1]); err != nil {
				return err
			}
		}
		if stop-i > step {
			break
		}
	}
	return nil
}
