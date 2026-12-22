package catalog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"app/internal/money"
)

// Fixed reports whether every call costs the same, whatever its arguments.
func (p Pricing) Fixed() bool {
	return !slices.ContainsFunc(p.Price, func(l PriceLine) bool { return l.When != nil || l.Units != nil })
}

// ExampleCharge is the most a call with the tool's example arguments can cost.
func (t Tool) ExampleCharge() (money.Micro, error) {
	args, err := t.exampleArgs()
	if err != nil {
		return 0, err
	}

	return MaxCharge(t.Pricing.Price, args)
}

// MaxCharge computes the reservation for price or cost lines using requested limits.
func MaxCharge(lines []PriceLine, args Args) (money.Micro, error) {
	return charge(lines, args, nil)
}

// ActualCharge caps settlement at MaxCharge. It returns ErrUnpriceable if a
// matching unit charge needs an array that cannot be read from the JSON response.
func ActualCharge(lines []PriceLine, args Args, response []byte) (money.Micro, error) {
	var root map[string]any
	return charge(lines, args, func(path string) (int64, error) {
		if root == nil {
			dec := json.NewDecoder(bytes.NewReader(response))
			dec.UseNumber()
			if !utf8.Valid(response) || !json.Valid(response) || dec.Decode(&root) != nil {
				return 0, ErrUnpriceable
			}
		}
		var node any = root
		for key := range strings.SplitSeq(path, ".") {
			switch current := node.(type) {
			case map[string]any:
				node = current[key]
			case []any:
				index, err := strconv.Atoi(key)
				if err != nil || index < 0 || index >= len(current) {
					return 0, fmt.Errorf("%w: missing array entry at %s", ErrUnpriceable, path)
				}
				node = current[index]
			default:
				return 0, fmt.Errorf("%w: invalid path %s", ErrUnpriceable, path)
			}
		}
		items, ok := node.([]any)
		if !ok {
			return 0, fmt.Errorf("%w: expected array at %s", ErrUnpriceable, path)
		}
		return int64(len(items)), nil
	})
}

func charge(lines []PriceLine, args Args, count func(string) (int64, error)) (money.Micro, error) {
	if args.values == nil {
		return 0, ErrInvalidArgs
	}
	var total money.Micro
	for _, line := range lines {
		applies, err := matches(line.When, args)
		if err != nil {
			return 0, err
		}
		if !applies {
			continue
		}

		blocks, err := blockCount(line.Units, args, count)
		if err != nil {
			return 0, err
		}
		total, err = addCharge(total, line.AmountMicro, blocks)
		if err != nil {
			return 0, err
		}
	}
	return total, nil
}

func matches(w *When, args Args) (bool, error) {
	if w == nil {
		return true, nil
	}
	value, ok := args.values[w.Param].(string)
	if !ok {
		return false, fmt.Errorf("%w: %s", ErrInvalidArgs, w.Param)
	}
	return slices.Contains(w.In, value), nil
}

func blockCount(u *Units, args Args, count func(string) (int64, error)) (int64, error) {
	if u == nil {
		return 1, nil
	}
	n, ok := unitCount(args.values[u.Param])
	if !ok {
		return 0, fmt.Errorf("%w: %s", ErrInvalidArgs, u.Param)
	}
	if count != nil {
		actual, err := count(u.Response)
		if err != nil {
			return 0, err
		}
		n = min(n, actual)
	}
	if n <= u.Free {
		return 0, nil
	}
	return 1 + (n-u.Free-1)/u.Per, nil
}

// unitCount reads a units param: an integer, or an array counted by its length.
func unitCount(v any) (int64, bool) {
	switch v := v.(type) {
	case int64:
		return v, true
	case []any:
		return int64(len(v)), true
	}
	return 0, false
}

func addCharge(total, amount money.Micro, blocks int64) (money.Micro, error) {
	if blocks == 0 {
		return total, nil
	}
	if amount <= 0 || money.Micro(blocks) > (math.MaxInt64-total)/amount {
		return 0, ErrUnpriceable
	}
	return total + amount*money.Micro(blocks), nil
}
