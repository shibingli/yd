// 本文件把框架文档随生成项目一起发布：生成项目得到的是与框架仓库逐字节相同的指南，而不是外链或第二份副本。
// This file ships the framework guides with every generated project: a project receives the same bytes as the
// framework repository instead of external links or a second copy that could drift.

package scaffold

import (
	"fmt"
	"path"
	"strings"

	frameworkdocs "github.com/shibingli/yd/docs"
	"github.com/shibingli/ydx/errs"
)

// developerGuidePath 是生成项目里由模板直接渲染的协同约束文档，路径相对 docs/。
// developerGuidePath is the collaboration contract rendered directly from a project template,
// relative to docs/.
const developerGuidePath = "开发规范/前后端协同约束.md"

// frameworkDocFiles is the ordered list of guides copied into a generated project. The framework
// release manual and the read-only requirement baseline stay out: they describe the framework
// repository itself, not the application built from it. Paths follow the CMMI process-area layout.
// | frameworkDocFiles 是复制进生成项目的指南顺序。框架发布手册与只读需求基线不在此列：它们描述
// 框架仓库本身，而不是由它构建的应用。路径遵循 CMMI 过程域分层。
var frameworkDocFiles = []string{
	// Development standards | 开发规范
	"开发规范/前端界面开发指南.md",
	"开发规范/前端组件库指南.md",
	"开发规范/图标资源规范.md",
	// Technical solution | 技术方案
	"技术方案/模板引擎设计与性能分析.md",
	// Verification and validation | 测试与验收
	"测试与验收/验收记录.md",
	// Product usage guides | 使用指南
	"使用指南/框架使用手册.md",
	"使用指南/模板引擎使用指南.md",
	"使用指南/二级缓存.md",
	"使用指南/缓存数据库与异步队列.md",
	"使用指南/数据库方言.md",
	"使用指南/实时传输.md",
	"使用指南/节点身份.md",
	"使用指南/运行时垃圾回收.md",
	"使用指南/定时任务调度.md",
	"使用指南/验证码.md",
	"使用指南/数据字典.md",
	"使用指南/站内消息中心.md",
	"使用指南/通用附件.md",
	"使用指南/流程引擎.md",
	"使用指南/中间件运行时指标.md",
	"使用指南/应用防火墙.md",
}

// frameworkDocs loads the selected guides and builds the local documentation index. |
// frameworkDocs 加载选中的指南并生成本地文档索引。
func frameworkDocs(name string) ([]plannedFile, error) {
	type entry struct {
		path  string
		title string
	}
	entries := make([]entry, 0, len(frameworkDocFiles)+1)
	// The collaboration contract is rendered from the project template; the index still links it. | 协同约束由项目模板生成，索引里也要列出它。
	entries = append(entries, entry{path: developerGuidePath, title: "前后端协同约束"})
	files := make([]plannedFile, 0, len(frameworkDocFiles)+2)
	for _, nameInDocs := range frameworkDocFiles {
		data, err := frameworkdocs.FS.ReadFile(nameInDocs)
		if err != nil {
			return nil, errs.WrapDetail(err, ErrTemplateRead, "docs/%[1]s | 文档=%[1]s", nameInDocs)
		}
		entries = append(entries, entry{path: nameInDocs, title: docTitle(nameInDocs, data)})
		files = append(files, plannedFile{
			path:    projectPrefix(name) + "docs/" + nameInDocs,
			content: data,
		})
	}

	var index strings.Builder
	index.WriteString("# 项目文档总览\n\n")
	index.WriteString("本目录由 `yd new` 随项目生成：除 `开发规范/前后端协同约束.md` 由项目模板生成、\n")
	index.WriteString("本文件为索引外，其余指南与框架仓库的 `docs/**` 逐字节一致，\n")
	index.WriteString("修改框架文档后重新生成项目即可同步。\n\n")
	index.WriteString("Development constraints live in [开发规范/前后端协同约束.md](开发规范/前后端协同约束.md); ")
	index.WriteString("the guides below describe the framework features wired into this project.\n")
	currentDir := ""
	for _, e := range entries {
		dir := path.Dir(e.path)
		if dir != currentDir {
			if currentDir != "" {
				index.WriteString("\n")
			}
			fmt.Fprintf(&index, "## %s\n\n", dir)
			currentDir = dir
		}
		fmt.Fprintf(&index, "- [%s](%s)\n", e.title, e.path)
	}
	files = append(files, plannedFile{
		path:    projectPrefix(name) + "docs/文档总览.md",
		content: []byte(index.String()),
	})
	return files, nil
}

// docTitle returns the first level-one heading, or the file name when a guide has none. |
// docTitle 返回首个一级标题；指南没有标题时回退到文件名。
func docTitle(file string, data []byte) string {
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			if title := strings.TrimSpace(strings.TrimPrefix(line, "# ")); title != "" {
				return title
			}
		}
	}
	return file
}
