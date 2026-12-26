package gtktext_test

import (
	"fmt"

	"github.com/cardok/golib/text/gtktext"
)

func Example() {
	// Escape your unvalidated input before adding tags, or the display can be broken.
	fmt.Println("Escape:", gtktext.Escape("&<>"))

	// Tags
	fmt.Println(gtktext.Big("Big"))
	fmt.Println(gtktext.Small("Small"))
	fmt.Println(gtktext.Bold("Bold"))
	fmt.Println(gtktext.Mono("Mono"))
	fmt.Println(gtktext.Italic("Italic"))
	fmt.Println(gtktext.Strike("Strike"))
	fmt.Println(gtktext.Sub("Sub"))
	fmt.Println(gtktext.Sup("Sup"))
	fmt.Println(gtktext.Underline("Underline"))

	// Span
	fmt.Println(gtktext.Span("Span", map[gtktext.SpanAttribute]string{
		gtktext.AttrBackground: "red",
	}))

	// Others
	fmt.Println(gtktext.URI("URI", "text"))
	fmt.Println(gtktext.List("List", "item 2"))

	// Output:
	// Escape: &amp;&lt;&gt;
	// <big>Big</big>
	// <small>Small</small>
	// <b>Bold</b>
	// <tt>Mono</tt>
	// <i>Italic</i>
	// <s>Strike</s>
	// <sub>Sub</sub>
	// <sup>Sup</sup>
	// <u>Underline</u>
	// <span background="red">Span</span>
	// <a href="URI">text</a>
	//  * List
	//  * item 2
}
