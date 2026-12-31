package workerpool

import (
	"fmt"
	"math/rand"
)


/* *****************************************************************************
Description :
Returns maximum value of the given two values.

Receiver    : NA

Implements  : NA

Arguments   :
1> a int
2> b int

Return value:
1> int: Maximum of the given arguments.

Additional note: NA
***************************************************************************** */
func maxint(a int, b int) int {
	if a < b {
		return b
	}

	return a
}


/* *****************************************************************************
Description :
Returns minimum of the given two int type values.

Receiver    : NA

Implements  : NA

Arguments   :
1> a int
2> b int

Return value:
1> int: Mininum of the given arguments.

Additional note: NA
***************************************************************************** */
func minint(a int, b int) int {
	if a > b {
		return b
	}

	return a
}


/* *****************************************************************************
Description :
Generates a random number in the given range of min through max values.
Both min and max are inclusive.
There're 2 tricks in using the equation 
((max - min) + 1) + min

Typically, half-open interval [0,n) is the territory of rand.Intn(n)
However, additing 1 to max-min makes the n value inclusive to the range.
And, offsetting min in the raturned value of rand.Intn() slides the minimum value, ie, 0 to min.
Therefore, rand.Intn(max - min + 1) + min makes the range [min, max]

Receiver    : NA

Implements  : NA

Arguments   :
1> min int: Minimum value of the range.
2> max int: Maximum value of the range.

Return value:
1> int: A random value in the given range range.

Additional note:
It's assumed that the application's main() functions has already called
rand.Seed(time.Now().UnixNano()) for seeding to nanoseconds granularity.
***************************************************************************** */
func RandomInt(min int, max int) int {
	if min >= max {
		return -1
	}

	return rand.Intn(max - min + 1) + min
}


/* *****************************************************************************
Description :
Generates a uuid of type string of given length.

Receiver    : NA

Implements  : NA

Arguments   :
1> uuid_len int

Return value:
1> string: Generated uuid.
2> error: Error if any.

Additional note: NA
It's assumed that the application's main() functions has already called
rand.Seed(time.Now().UnixNano()) for seeding to nanoseconds granularity.
***************************************************************************** */
func GetUUID(uuid_len int) (string, error) {
	uuidBuffer := make([]byte, uuid_len)
	if _, err := rand.Read(uuidBuffer); err != nil {
		fmt.Printf("reading random string: %s", err.Error())
		return "", err
	}
	if (uuidBuffer == nil) || (len(uuidBuffer) < 1) {
		fmt.Printf("nil or empty uuidBuffer.")
		return "", fmt.Errorf("nil or empty uuidBuffer.")
	}

	uuid := fmt.Sprintf("%x%x%x%x%x", uuidBuffer[0:6], uuidBuffer[6:8], uuidBuffer[8:10], uuidBuffer[10:12], uuidBuffer[12:])  // with uuidBuffer := make([]byte, 20)
	fmt.Printf("len(uuidBuffer): %d,  uuid: %s\n", len(uuidBuffer), uuid)

	return uuid, nil
}
