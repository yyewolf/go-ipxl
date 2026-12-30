package ipxl

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
)

const CHUNK_SIZE = 12288

func (disp *display) SendImage(ctx context.Context, image image.Image) error {
	width, height, err := disp.GetScreenSize(ctx)
	if err != nil {
		return fmt.Errorf("failed to get screen size: %v", err)
	}

	// Convert image to RGB byte array
	rgbData := NewBitmapProcessor(width, height).ImageToRGB(image)

	err = disp.sendContent(ctx, TYPE_CAMERA, rgbData)
	if err != nil {
		return fmt.Errorf("failed to send image using chunk protocol: %v", err)
	}

	return nil
}

func (disp *display) SendGIF(ctx context.Context, data []byte) error {
	return disp.sendContent(ctx, TYPE_GIF, data)
}

func (disp *display) SendPNG(ctx context.Context, data []byte) error {
	return disp.sendContent(ctx, TYPE_IMAGE, data)
}

func (disp *display) sendContent(ctx context.Context, encoding int, data []byte) error {
	if len(data) == 0 {
		return errors.New("empty content")
	}

	packetBuilder := NewPacketBuilder()

	for offset := 0; offset < len(data); offset += CHUNK_SIZE {
		if err := ctx.Err(); err != nil {
			return err
		}

		chunk := data[offset:min(offset+CHUNK_SIZE, len(data))]

		option := 0
		if offset > 0 {
			option = 2
		}

		payload := packetBuilder.Payload(encoding, chunk, data, option, len(data), 100)

		if err := disp.SendData(payload); err != nil {
			return fmt.Errorf(
				"failed to send chunk at offset %d: %w",
				offset, err,
			)
		}
	}

	return nil
}

// rawSendPixels sends using the DIY pixel protocol (like Python code)
func (disp *display) rawSendPixels(rgbData []byte, width, height int) error {
	positions := make(map[color.RGBA][]Position)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			idx := (y*width + x) * 3
			rgb := color.RGBA{
				R: rgbData[idx],
				G: rgbData[idx+1],
				B: rgbData[idx+2],
				A: 255,
			}

			// Skip black pixels (off)
			if rgb.R == 0 && rgb.G == 0 && rgb.B == 0 {
				continue
			}

			// Group pixels by color for efficient transmission
			if positions[rgb] == nil {
				positions[rgb] = make([]Position, 0)
			}
			positions[rgb] = append(positions[rgb], Position{X: x, Y: y})
		}
	}

	for rgb, pos := range positions {
		err := disp.SendPixels(rgb, pos)
		if err != nil {
			return fmt.Errorf("failed to send pixels: %v", err)
		}
	}

	return nil
}
