package main

import (
	"context"
	"log"
	"strconv"

	"github.com/emprcl/runal"
	"github.com/gliderlabs/ssh"
)

func main() {
	ssh.Handle(func(s ssh.Session) {
		runal.Run(context.Background(), s, setup, draw, runal.WithOnKey(onKey), runal.WithOnMouseClick(onMouseClick))
	})
	log.Fatal(ssh.ListenAndServe(":2222", nil))

}

func setup(c *runal.Canvas) {}

func draw(c *runal.Canvas) {
	c.Clear()
	c.Circle(c.MouseX, c.MouseY, 5)
}

func onKey(c *runal.Canvas, e runal.KeyEvent) {
	if e.Key == "space" {
		color := c.Random(0, 255)
		colorStr := strconv.FormatFloat(color, 'f', -1, 64)
		c.BackgroundBg(colorStr)
	}
}

func onMouseClick(c *runal.Canvas, e runal.MouseEvent) {
	color := c.Random(0, 255)
	colorStr := strconv.FormatFloat(color, 'f', -1, 64)
	c.BackgroundBg(colorStr)
}
