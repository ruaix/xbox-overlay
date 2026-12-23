package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"time"

	"xbox-overlay/internal/model"
	"xbox-overlay/internal/render"
)

func main() {
	now := time.Now()
	hist := model.NewInputHistory(8)
	for _, e := range []model.HistoryEntry{
		{Label: "LT", Kind: "T", Time: now.Add(-1200 * time.Millisecond)},
		{Label: "U", Kind: "D", Time: now.Add(-900 * time.Millisecond)},
		{Label: "X", Kind: "X", Time: now.Add(-600 * time.Millisecond)},
		{Label: "Y", Kind: "Y", Time: now.Add(-400 * time.Millisecond)},
		{Label: "RB", Kind: "T", Time: now.Add(-200 * time.Millisecond)},
		{Label: "A", Kind: "A", Time: now.Add(-50 * time.Millisecond)},
	} {
		hist.Entries = append(hist.Entries, e)
	}

	idle := model.GamepadState{Connected: true, Slot: 0}
	active := model.GamepadState{
		Connected: true,
		Slot:      0,
		Buttons:   model.BtnA | model.BtnY | model.BtnRB | model.BtnDPadRight | model.BtnLeftThumb,
		LT:        0.55,
		RT:        0.92,
		LX:        -0.72,
		LY:        0.58,
		RX:        0.85,
		RY:        -0.35,
	}

	r1 := render.NewRenderer(model.ThemeWhite, 1.0, false)
	img1 := r1.RenderFrame(idle, nil, now).ToNRGBA()

	r2 := render.NewRenderer(model.ThemeWhite, 1.0, true)
	img2 := r2.RenderFrame(active, hist, now).ToNRGBA()

	r3 := render.NewRenderer(model.ThemeDark, 1.0, true)
	img3 := r3.RenderFrame(active, hist, now).ToNRGBA()

	r4 := render.NewRenderer(model.ThemeGlass, 1.0, true)
	img4 := r4.RenderFrame(active, hist, now).ToNRGBA()

	// Compose 2x2 showcase on a dark game-like slate backdrop with subtle grid
	sheet := image.NewNRGBA(image.Rect(0, 0, 780, 680))
	for y := 0; y < 680; y++ {
		for x := 0; x < 780; x++ {
			c := color.NRGBA{28, 33, 44, 255}
			if (x/24+y/24)%2 == 0 {
				c = color.NRGBA{34, 40, 54, 255}
			}
			sheet.SetNRGBA(x, y, c)
		}
	}

	draw.Draw(sheet, image.Rect(20, 20, 20+img1.Bounds().Dx(), 20+img1.Bounds().Dy()), img1, image.Point{}, draw.Over)
	draw.Draw(sheet, image.Rect(400, 20, 400+img2.Bounds().Dx(), 20+img2.Bounds().Dy()), img2, image.Point{}, draw.Over)
	draw.Draw(sheet, image.Rect(20, 350, 20+img3.Bounds().Dx(), 350+img3.Bounds().Dy()), img3, image.Point{}, draw.Over)
	draw.Draw(sheet, image.Rect(400, 350, 400+img4.Bounds().Dx(), 350+img4.Bounds().Dy()), img4, image.Point{}, draw.Over)

	out := "/home/antigravity/.gemini/jetski/brain/v1/default/jetski_remote_agents_3p_devbox/72e5a498-5e80-4531-b8a6-f1298f2b61af/scratch/preview.png"
	_ = os.MkdirAll("/home/antigravity/.gemini/jetski/brain/v1/default/jetski_remote_agents_3p_devbox/72e5a498-5e80-4531-b8a6-f1298f2b61af/scratch", 0755)
	f, err := os.Create(out)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, sheet); err != nil {
		panic(err)
	}
}
