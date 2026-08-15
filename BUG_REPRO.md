# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

7 分钟调度间隔下，车辆只差 1Wh 达到离场目标时，Planner.Plan 返回 charge power rounds to zero energy，导致计划无法生成。请修复这个小额补能问题，确保生成可执行的充电动作并准确达到目标 SOC；同时保持现有调度行为和全量测试通过。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gogo-31
- 仓库地址：https://github.com/zhanglei10281852-gif/gogo-31.git
- parent SHA：15a0a6c2e96817c8635d047c8d0d92513444c40a

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gogo-31.git bug-repro
cd bug-repro
git checkout --detach 15a0a6c2e96817c8635d047c8d0d92513444c40a
go test ./dispatch -run "^TestPlanChargesOneWhInShortInterval$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./dispatch -run "^TestPlanChargesOneWhInShortInterval$" -count=1 -v
=== RUN   TestPlanChargesOneWhInShortInterval
    short_interval_test.go:32: plan a one Wh top-up: plan interval 0: charge power rounds to zero energy
--- FAIL: TestPlanChargesOneWhInShortInterval (0.00s)
FAIL
FAIL	gridflex/dispatch	0.002s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./dispatch -run "^TestPlanChargesOneWhInShortInterval$" -count=1 -v
=== RUN   TestPlanChargesOneWhInShortInterval
    short_interval_test.go:32: plan a one Wh top-up: plan interval 0: charge power rounds to zero energy
--- FAIL: TestPlanChargesOneWhInShortInterval (0.01s)
FAIL
FAIL	gridflex/dispatch	0.114s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

7 分钟间隔的一瓦时补能产生恰好 1Wh 的电网能量和电池增量，最终 SOC 达标且计划可行；既有测试不回归；双架构定向/全量/build/vet 通过。
