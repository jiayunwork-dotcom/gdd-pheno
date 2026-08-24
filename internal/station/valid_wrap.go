package station

import "fmt"

func flattenStErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("积温算例被拒绝")
}
