package snowflake

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	// Epoch is the custom epoch time (Unix time in milliseconds) used as the starting point
	// for the timestamp component of the snowflake ID (January 1, 2015 00:00:00.000 UTC).
	Epoch = 1420070400000
	// TimestampShift is the number of bits to shift the timestamp component.
	TimestampShift = 22
	// WorkerIDShift is the number of bits to shift the worker ID component.
	WorkerIDShift = 17
	// ProcessIDShift is the number of bits to shift the process ID component.
	ProcessIDShift = 12
	// WorkerIDMask is the bitmask for the 5-bit worker ID component.
	WorkerIDMask = 0x1F
	// ProcessIDMask is the bitmask for the 5-bit process ID component.
	ProcessIDMask = 0x1F
	// SequenceMask is the bitmask for the 12-bit sequence component.
	SequenceMask = 0xFFF
)

const (
	// MinID is the smallest possible snowflake ID (0).
	MinID = ID(0)
	// MaxID is the largest possible snowflake ID.
	MaxID = ID(^uint64(0))
	// FirstDiscordSnowflake is the ID of the first-ever Discord snowflake.
	FirstDiscordSnowflake = ID(175928847299117063)
)

var (
	// ErrInvalidSnowflake is returned when a string contains invalid characters during parsing.
	ErrInvalidSnowflake = errors.New("invalid snowflake")
	// ErrOutOfRange is returned when a parsed snowflake ID is outside the valid time range.
	ErrOutOfRange = errors.New("snowflake out of valid range")
	// AllowUnquoted determines if JSON unmarshaling should allow unquoted numeric strings.
	AllowUnquoted = false
)

var (
	nullBytes = []byte("null")
)

// ID is a 64-bit unsigned integer representing a unique snowflake identifier.
type ID uint64

var digitTable = [256]int8{
	-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
	-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
	-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
	0, 1, 2, 3, 4, 5, 6, 7, 8, 9, -1, -1, -1, -1, -1, -1,
	-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
	-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
	-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
	-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
	-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
	-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
	-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
	-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
	-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
	-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
	-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
	-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1,
}

// Parse converts a string representation of a snowflake ID into an ID type.
// It accepts "null" as ID(0).
func Parse(str string) (ID, error) {
	n := len(str)
	if n == 0 || (n == 4 && str == "null") {
		return 0, nil
	}

	var result uint64
	for i := range n {
		digit := digitTable[str[i]]
		if digit < 0 {
			return 0, fmt.Errorf("%w: invalid character '%c'", ErrInvalidSnowflake, str[i])
		}
		result = result*10 + uint64(digit)
	}

	return ID(result), nil
}

// ParseStrict parses and validates a snowflake is within Discord's valid range.
// It returns ErrOutOfRange if the ID's time component is outside expected boundaries.
func ParseStrict(str string) (ID, error) {
	id, err := Parse(str)
	if err != nil {
		return 0, err
	}
	if !id.IsValid() {
		return 0, ErrOutOfRange
	}
	return id, nil
}

// MustParse parses a string into a snowflake ID and panics on error.
func MustParse(str string) ID {
	id, err := Parse(str)
	if err != nil {
		panic(err)
	}
	return id
}

// Getenv returns the value of the environment variable named by the key and parses it as a snowflake.
// If the key is not found or the value is unparsable, it returns ID(0).
func Getenv(key string) ID {
	snowflake, _ := LookupEnv(key)
	return snowflake
}

// LookupEnv returns the value of the environment variable named by the key and parses it as a snowflake.
// It returns the ID and a boolean indicating if the key was found in the environment.
func LookupEnv(key string) (ID, bool) {
	env, found := os.LookupEnv(key)
	if !found {
		return 0, false
	}
	snowflake, _ := Parse(env)
	return snowflake, true
}

// New creates a new snowflake ID from all components: timestamp, worker ID, process ID, and sequence.
func New(timestamp time.Time, workerID, processID uint8, sequence uint16) ID {
	ms := uint64(timestamp.UnixMilli() - Epoch)
	return ID((ms << TimestampShift) |
		(uint64(workerID&WorkerIDMask) << WorkerIDShift) |
		(uint64(processID&ProcessIDMask) << ProcessIDShift) |
		uint64(sequence&SequenceMask))
}

// NewFromTimestamp creates a new snowflake ID from timestamp with worker, process, and sequence set to 0.
func NewFromTimestamp(timestamp time.Time) ID {
	return ID((timestamp.UnixMilli() - Epoch) << TimestampShift)
}

// NewRange creates min and max snowflake IDs for a time range (inclusive).
// The max ID is generated by setting the worker, process, and sequence bits to their maximum value (0x3FFFFF).
func NewRange(start, end time.Time) (min, max ID) {
	min = NewFromTimestamp(start)
	max = ID((end.UnixMilli()-Epoch)<<TimestampShift | 0x3FFFFF)
	return
}

// MarshalJSON marshals the snowflake ID into a JSON string.
// Performance (~20ns, 1 heap allocation for the return slice).
// Note: Benchmarks may show 0 allocs due to compiler optimizations when the result
// is discarded, but real-world usage will have 1 allocation for the returned []byte.
func (id ID) MarshalJSON() ([]byte, error) {
	if id == 0 {
		return nullBytes, nil
	}
	// Stack buffer large enough for any uint64 (20 digits max + quotes)
	var tmp [22]byte
	i := len(tmp)

	u := uint64(id)
	for u > 0 {
		i--
		tmp[i] = byte('0' + (u % 10))
		u /= 10
	}

	nd := len(tmp) - i

	out := make([]byte, nd+2)
	out[0] = '"'
	copy(out[1:], tmp[i:])
	out[len(out)-1] = '"'
	return out, nil
}

// UnmarshalJSON unmarshals the snowflake ID from a JSON string.
// It handles quoted strings and optionally unquoted strings if AllowUnquoted is true.
// It unmarshals "null" or "0" as ID(0).
func (id *ID) UnmarshalJSON(data []byte) error {
	n := len(data)

	if n == 4 && string(data) == "null" {
		*id = 0
		return nil
	}
	if n == 1 && data[0] == '0' {
		*id = 0
		return nil
	}

	if n >= 2 && data[0] == '"' && data[n-1] == '"' {
		data = data[1 : n-1]
	} else if !AllowUnquoted {
		return fmt.Errorf("failed to unquote snowflake")
	}

	i, err := strconv.ParseUint(string(data), 10, 64)
	if err != nil {
		return fmt.Errorf("failed to parse snowflake: %w", err)
	}
	*id = ID(i)
	return nil
}

// String returns a string representation of the snowflake ID.
func (id ID) String() string {
	if id == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf) - 1
	n := uint64(id)
	for n >= 10 {
		buf[i] = byte('0' + n%10)
		n /= 10
		i--
	}
	buf[i] = byte('0' + n)
	return string(buf[i:])
}

// IsZero returns true if the snowflake is ID(0).
func (id ID) IsZero() bool {
	return id == 0
}

// Valid returns true if the snowflake is greater than 0.
func (id ID) Valid() bool {
	return id > 0
}

// IsValid returns true if the snowflake is within Discord's theoretical valid range.
// The range check ensures the ID is not before the Epoch and not unrealistically far into the future (24 hours from now).
func (id ID) IsValid() bool {
	if id == 0 {
		return false
	}
	timestamp := id.Time()
	return !timestamp.Before(time.UnixMilli(Epoch)) && !timestamp.After(time.Now().Add(24*time.Hour))
}

// Time returns the time.Time the snowflake was created by extracting the timestamp component.
// It returns an empty time.Time{} for ID(0).
func (id ID) Time() time.Time {
	if id == 0 {
		return time.Time{}
	}
	return time.UnixMilli(int64(id>>TimestampShift + Epoch))
}

// WorkerID returns the id of the worker the snowflake was created on, using a 5-bit mask.
func (id ID) WorkerID() uint8 {
	return uint8((id >> WorkerIDShift) & WorkerIDMask)
}

// ProcessID returns the id of the process the snowflake was created on, using a 5-bit mask.
func (id ID) ProcessID() uint8 {
	return uint8((id >> ProcessIDShift) & ProcessIDMask)
}

// Sequence returns the sequence number of the snowflake, using a 12-bit mask.
func (id ID) Sequence() uint16 {
	return uint16(id & SequenceMask)
}

// Deconstruct returns DeconstructedSnowflake with all components of the ID.
func (id ID) Deconstruct() DeconstructedSnowflake {
	return DeconstructedSnowflake{
		Time:      id.Time(),
		WorkerID:  id.WorkerID(),
		ProcessID: id.ProcessID(),
		Sequence:  id.Sequence(),
	}
}

// Before returns true if this snowflake ID was created before the other (i.e., numerically smaller).
func (id ID) Before(other ID) bool {
	return id < other
}

// After returns true if this snowflake ID was created after the other (i.e., numerically larger).
func (id ID) After(other ID) bool {
	return id > other
}

// Equal returns true if both snowflakes are equal.
func (id ID) Equal(other ID) bool {
	return id == other
}

// Compare returns -1 if id < other, 0 if id == other, 1 if id > other.
func (id ID) Compare(other ID) int {
	if id < other {
		return -1
	}
	if id > other {
		return 1
	}
	return 0
}

// IsBetween returns true if the snowflake is between start and end (inclusive).
func (id ID) IsBetween(start, end ID) bool {
	return id >= start && id <= end
}

// DeconstructedSnowflake contains the properties used by Discord for each snowflake ID.
type DeconstructedSnowflake struct {
	Time      time.Time
	WorkerID  uint8
	ProcessID uint8
	Sequence  uint16
}
