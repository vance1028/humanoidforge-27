# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

两个独立服务实例设置不同业务时钟后，后设置的时钟会改变先前实例的过期判断，导致原本有效的批量机器人任务请求突然被判定过期。请先不要修改代码，定位跨实例状态污染的来源并给出可重复证据。

## 含 Bug 版本

- 仓库：vance1028/humanoidforge-27
- 仓库地址：https://github.com/vance1028/humanoidforge-27.git
- parent SHA：8ae9950ad4ef7dc90d3b052e0aaca60f08aa95d2

## 复现步骤

```bash
git clone -- https://github.com/vance1028/humanoidforge-27.git bug-repro
cd bug-repro
git checkout --detach 8ae9950ad4ef7dc90d3b052e0aaca60f08aa95d2
go test ./internal/service -run "^TestServiceClockOverridesRemainIsolated$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service -run "^TestServiceClockOverridesRemainIsolated$" -count=1 -v
=== RUN   TestServiceClockOverridesRemainIsolated
    clock_isolation_contract_test.go:24: second service clock was changed by first service: task expired
--- FAIL: TestServiceClockOverridesRemainIsolated (0.00s)
FAIL
FAIL	personal-robot-control/internal/service	0.002s
FAIL

```

stderr：

```text
warning: internal/service/clock_isolation_contract_test.go has type 100755, expected 100644
warning: internal/service/clock_isolation_contract_test.go has type 100755, expected 100644

```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service -run "^TestServiceClockOverridesRemainIsolated$" -count=1 -v
=== RUN   TestServiceClockOverridesRemainIsolated
    clock_isolation_contract_test.go:24: second service clock was changed by first service: task expired
--- FAIL: TestServiceClockOverridesRemainIsolated (0.01s)
FAIL
FAIL	personal-robot-control/internal/service	0.162s
FAIL

```

stderr：

```text
warning: internal/service/clock_isolation_contract_test.go has type 100755, expected 100644
warning: internal/service/clock_isolation_contract_test.go has type 100755, expected 100644

```

## 通过条件

准确说明实例时钟如何被转接到进程级可变状态、一个实例的覆盖如何改变另一个实例后续调用，以及该污染为何改变过期校验遥测记录。
结论必须包含具体 Go 文件、具体符号、错误行为及其导致题面症状的完整因果机制，并提供实际代码阅读或定向复现证据。
先不要修改代码；目标仓库必须保持零改动，不得用猜测、泛化描述或修复方案代替根因证据。
