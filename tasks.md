# 任务清单

## Task 1: 更新主题命名和上下文 ✅

- [x] 修改 ThemeContext.tsx：将 'dark' 改为 'star'，变量名 darkTheme 改为 starTheme
- [x] 修改 ThemeToggle.tsx：更新 Tooltip 提示文字（"切换到星空主题"/"切换到白色主题"）
- [x] 验证 TypeScript 编译通过

### 修改详情：
1. **ThemeContext.tsx**:
   - `ThemeMode` 类型：`'dark'` → `'star'`
   - 变量名：`darkTheme` → `starTheme`
   - 切换逻辑：`'dark'` → `'star'`
   - localStorage 键值保持不变：`'theme-mode'`

2. **ThemeToggle.tsx**:
   - 变量名：`isDark` → `isStar`
   - Tooltip 提示文字：
     - 星空主题时："切换到白色主题"
     - 白色主题时："切换到星空主题"
   - 图标保持不变（月亮/太阳）

## Task 2: 优化全局样式变量 ✅

- [x] 将所有 `[data-theme='dark']` 选择器改为 `[data-theme='star']`
- [x] 更新 CSS 变量名称（--dark-* 改为 --star-*）
- [x] 提高文字颜色对比度（--text-primary: #ffffff, --text-secondary: #e4e6eb, --text-tertiary: #b0b3b8）
- [x] 优化边框颜色（--border-color: #1e3a5f, --border-color-light: #0f1729）

### 修改详情：
1. **选择器重命名**：`[data-theme='dark']` → `[data-theme='star']`
2. **新增 star 前缀变量**：保留原有全局变量的同时，增加 `--star-*` 系列变量
3. **颜色对比度优化**：
   - 主文字：#e4e6eb → **#ffffff** (纯白色)
   - 次要文字：#b0b3b8 → **#e4e6eb** (更亮)
   - 三级文字：#8a8d91 → **#b0b3b8** (更亮)
4. **边框色优化**：
   - 主边框：#2d3748 → **#1e3a5f** (更深的蓝灰色)
   - 浅边框：#1e2742 → **#0f1729** (更深)

## Task 3: 增强星空视觉效果 ✅

- [x] 在 `[data-theme='star'] .ant-layout::after` 中添加星星点缀效果
- [x] 使用 box-shadow 技术创建 16 个星星点
- [x] 星星具有不同透明度（0.5-0.9）模拟真实星空层次感

### 实现方式：
- 使用 CSS `::after` 伪元素 + `box-shadow` 多重阴影技术
- 固定定位覆盖整个视口
- `pointer-events: none` 确保不影响交互
- 星星分布均匀覆盖屏幕各区域

## Task 4: 修复组件白边问题 ✅

- [x] Card 组件：background: #1e2742, border-color: #1e3a5f
- [x] Input/Select 组件：background: #0f1729, border-color: #1e3a5f, 聚焦时使用主色调 #667eea
- [x] Table 组件：所有单元格 border-color: #1e3a5f, 表头 border-bottom: 2px solid #667eea
- [x] Modal 组件：content background: #0f1729, header background: #0a1628
- [x] Button 组件：default 按钮 background: #141b2d, 边框确保不是白色
- [x] 其他组件（Tag, Pagination, Menu, Alert, Descriptions, Divider）：统一使用深色背景和深蓝灰边框

## Task 5: 更新 Ant Design 主题配置 ✅

- [x] 将 darkTheme 变量重命名为 starTheme（已在 Task 1 完成）
- [x] 提高文字颜色对比度
  - colorTextBase: '#e4e6eb' → '#ffffff'
  - colorTextSecondary: '#b0b3b8' → '#e4e6eb'
  - colorTextTertiary: '#8a8d91' → '#b0b3b8'
- [x] 加深边框颜色
  - colorBorder: '#2d3748' → '#1e3a5f'
  - colorBorderSecondary: '#1e2742' → '#0f1729'
- [x] 调深组件背景色调
  - Layout.siderBg/headerBg: '#1e2742' → '#0f1729'
  - Input/Select.colorBgContainer: '#141b2d' → '#0f1729'
  - Card.colorBgContainer: '#1e2742' → '#0f1729'
  - Modal.contentBg: '#1e2742' → '#0f1729'
  - Modal.headerBg: '#1a2238' → '#0a1628'
- [x] 增强表格悬停效果
  - Table.rowHoverBg: 'rgba(102, 126, 234, 0.1)' → 'rgba(102, 126, 234, 0.15)'
- [x] 调整标签背景色
  - Tag.defaultBg: '#1a2238' → '#1e3a5f'
- [x] 调整菜单项颜色
  - Menu.darkItemBg: '#1e2742' → '#0f1729'

### 修改详情：
**文件**: `frontend/src/contexts/ThemeContext.tsx`

所有修改均应用于 `starTheme` 配置对象，`lightTheme` 保持不变。
