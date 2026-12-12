# AGENTS.md — tun-cake

TUN 层用户态 CAKE 队列算法项目。协作者请先读本文档。

## 仓库与协作

- GitHub：medivhc/tun-cake（公开仓库）
- 工作方式：每个工作项（W-xx）一个分支 `wNN-<slug>`，从 main 新建
- **只推自己的分支，绝不 push main**；合并由协调者验收后 squash 完成，标题必须带 W-xx
- 提交信息带 W-xx 前缀

## 技术约定

- 语言：Go 1.22+；依赖尽量少（TUN 用 wireguard/tun）
- 平台：Linux TUN（`wireguard/tun`）与 Windows/amd64 Wintun；其他平台明确返回 `tunio.ErrUnsupported`
- 算法实现以 Linux 内核 `net/sched/sch_cake.c` 与 FQ-CoDel 论文为蓝本，
  保留原文档中的常量与注释出处，便于对照
- 测试：Go test；AQM/整形行为用确定性合成流量断言（时序、丢弃、标记计数）

## 汇报格式

【进度】<worker> · W-xx · 时间 · 一句话状态

## 硬规则

1. 不在 main 上直接提交
2. 不引入重依赖（Web 框架、内核模块等）
3. 设计冲突：停下，在进度里提出，等协调者裁决
