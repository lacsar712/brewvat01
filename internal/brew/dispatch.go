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
	return PostOutbound(context.Background(), endpoint, payload)
}
