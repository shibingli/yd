// Package docs embeds the framework guides so the scaffold can ship the exact same bytes inside
// every generated project. | Package docs 内嵌框架文档，使脚手架能把逐字节相同的说明随每个生成项目一起发布。
//
// The embed directive deliberately covers every Markdown guide in the CMMI process-area
// subdirectories: the scaffold picks the guides a project should receive, while this package stays
// a mechanical container with no second copy to drift. The repository index at the docs root and
// the local working notes under 过程记录/ are intentionally excluded. | embed 指令刻意覆盖 CMMI
// 过程域子目录下的全部 Markdown 指南：由脚手架挑选项目应获得的指南，本包只是机械容器，不保存会
// 漂移的第二份副本。docs 根目录的仓库索引与 过程记录/ 下的本地工作笔记不在内嵌范围内。
package docs

import "embed"

// FS contains every Markdown guide in the CMMI process-area subdirectories. |
// FS 包含 CMMI 过程域子目录下的全部 Markdown 指南。
//
//go:embed 需求管理 技术方案 开发规范 测试与验收 配置与发布管理 使用指南
var FS embed.FS
