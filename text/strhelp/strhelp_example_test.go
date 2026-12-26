package strhelp_test

import (
	"fmt"

	"github.com/cardok/golib/text/strhelp"
)

func Example() {
	fmt.Println(strhelp.Separator("pre", "/", "post"))
	fmt.Println(strhelp.Separator("pre", "/", ""))
	fmt.Println(strhelp.Separator("", "/", "post"))
	fmt.Println(strhelp.Separator("", "/", ""))

	fmt.Println(strhelp.Parenthesis("gopher"))
	fmt.Println(strhelp.Bracket("gopher"))
	fmt.Println(strhelp.Parenthesis("") + strhelp.Bracket(""))
	fmt.Println(strhelp.YesNo(true), strhelp.YesNo(false))

	// Output:
	// pre/post
	// pre
	// post
	//
	// (gopher)
	// [gopher]
	//
	// Yes No
}
