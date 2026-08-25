package geom

import "fmt"

func formatDescribe(in Input, out Output) string {
	if out.Infinite {
		return fmt.Sprintf("straight (L=%.2f, W=%.2f): R=inf", in.L, in.W)
	}
	return fmt.Sprintf("straight (L=%.2f, W=%.2f)", in.L, in.W)
}
