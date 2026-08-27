package brew

import (
	"context"
	"fmt"
	"strings"
)

func HandleDispatch(ctx context.Context, endpoint string, payload []byte) error {
	if strings.TrimSpace(endpoint) == "" {
		return fmt.Errorf("empty Brew endpoint")
	}
	// Propagate the caller's ctx so a stop/cancel指令 reaches the in-flight
	// outbound POST instead of being severed here. context.Background() would
	// leave the tank-temp / CIP loop side reads dragging to the full client
	// timeout (场景786: 取消传播).
	return PostOutbound(ctx, endpoint, payload)
}
