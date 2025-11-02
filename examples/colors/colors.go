package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"strconv"

	"github.com/emprcl/runal"
	"github.com/gliderlabs/ssh"
)

func main() {
	// f, err := os.OpenFile("123.txt", os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600)
	// if err != nil {
	// 	panic(err)
	// }
	// defer f.Close()

	ssh.Handle(func(s ssh.Session) {
		runal.Run(context.Background(), s, setup, draw)
	})
	log.Fatal(ssh.ListenAndServe(":2222", nil))

}

func setup(c *runal.Canvas) {
	c.NoLoop()
}

func draw(c *runal.Canvas) {
	for i := range 256 {
		c.Push()
		c.Stroke(" ", "0", strconv.Itoa(i))
		c.Translate((i%16)*10, int(math.Floor(float64(i/16)))*3)
		c.Line(2, 1, 6, 1)
		c.Line(2, 2, 6, 2)
		c.Stroke(" ", "15", "0")
		text := fmt.Sprintf("%d", i)
		c.Text(text, 8, 1)
		c.Pop()
	}
}
