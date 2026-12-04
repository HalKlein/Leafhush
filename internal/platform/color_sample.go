// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：取色采样数据和像素格式转换。

package platform

// Sample 保存物理屏幕坐标、中心颜色及周围 9×9 的 COLORREF 像素。
// Pixels 按行排列，中心索引为 40，数据仅保留在内存中。
type Sample struct {
	X, Y   int
	Color  string
	Pixels [81]uint32
}

// dibToColorRef 将 32 位 BI_RGB 的 BGR 字节顺序转换为放大镜使用的 COLORREF。
func dibToColorRef(pixel uint32) uint32 {
	return (pixel>>16)&0xff | pixel&0xff00 | (pixel&0xff)<<16
}
