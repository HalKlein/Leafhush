// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：验证 DIB 与放大镜颜色格式转换。

package platform

import "testing"

// TestDIBColorOrder 确认整块采样不会交换红蓝通道，也不会将 DIB 高字节当作颜色。
func TestDIBColorOrder(t *testing.T) {
	for _, item := range []struct{ input, want uint32 }{{0x00ff0000, 0x000000ff}, {0x0000ff00, 0x0000ff00}, {0x000000ff, 0x00ff0000}, {0xff123456, 0x00563412}, {0x00ffffff, 0x00ffffff}} {
		if got := dibToColorRef(item.input); got != item.want {
			t.Fatalf("%08x -> %08x, want %08x", item.input, got, item.want)
		}
	}
}
