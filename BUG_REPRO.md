# 0005 并发复盘评分丢失复现

## Bug 是什么

员工与直属负责人近乎同时提交同一目标的自评和上级评分时，两个请求都会成功，但服务层分别读取同一份旧评分后再完整覆盖保存。后写入的一方会将另一方刚保存的字段覆盖为空，最终只剩后一人的评分和评语，最终分也按不完整数据计算。

## 如何触发

测试创建同一目标，并让自评和上级评分的两个 goroutine 在读取旧评分后同步放行写入。这样两个请求都基于同一陈旧快照提交，可以稳定观察到其中一类评分被覆盖丢失。

## 运行指令

```bash
go test ./internal/service -race -run '^TestConcurrentReviewSubmissionsPreserveBothScores$' -count=20
```

## 错误信息

含 Bug 的实现会在并发重复执行中丢失自评或上级评分，测试报告 `review was lost`；即使两个提交均返回成功，最终评分记录仍不完整。

## 错误堆栈

```text
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.08s)
    review_concurrency_test.go:98: manager review was lost: &{ID:9e813a55-8b6d-4fa9-a741-230960b9624b ObjectiveID:c99fa878-9a16-44f1-8eb3-559babc9b707 SelfScore:0xc000524568 SelfComment:self evidence ManagerScore:<nil> ManagerComment: FinalScore:0xc000524578 CreatedAt:2026-08-20 08:47:37.905056 +0000 UTC UpdatedAt:2026-08-20 08:47:37.905057 +0000 UTC}
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.06s)
    review_concurrency_test.go:95: self review was lost: &{ID:a89ba7f5-5278-48a8-be2e-b3549271d9b5 ObjectiveID:94aa0c9e-79a3-4fe9-8a78-4bb4ee54b4ad SelfScore:<nil> SelfComment: ManagerScore:0xc000136638 ManagerComment:manager evidence FinalScore:0xc000136648 CreatedAt:2026-08-20 08:47:37.967223 +0000 UTC UpdatedAt:2026-08-20 08:47:37.967224 +0000 UTC}
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.06s)
    review_concurrency_test.go:98: manager review was lost: &{ID:648ccfbb-9926-4eec-a37c-0d32e1f4785f ObjectiveID:263acd8f-b3f9-464f-a2fe-c9dfaf6e180d SelfScore:0xc0005888d8 SelfComment:self evidence ManagerScore:<nil> ManagerComment: FinalScore:0xc0005888e8 CreatedAt:2026-08-20 08:47:38.029476 +0000 UTC UpdatedAt:2026-08-20 08:47:38.029477 +0000 UTC}
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.06s)
    review_concurrency_test.go:95: self review was lost: &{ID:8e536937-a85c-405c-9c24-27134f43bb31 ObjectiveID:42e7e376-3a1b-4e4c-a086-57b906767bfd SelfScore:<nil> SelfComment: ManagerScore:0xc0005ed238 ManagerComment:manager evidence FinalScore:0xc0005ed248 CreatedAt:2026-08-20 08:47:38.091623 +0000 UTC UpdatedAt:2026-08-20 08:47:38.091624 +0000 UTC}
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.06s)
    review_concurrency_test.go:98: manager review was lost: &{ID:202c46a6-e27e-46c1-9bec-55c204081759 ObjectiveID:98329759-f181-4b6a-8dd6-0b8d1e51cede SelfScore:0xc0001e1008 SelfComment:self evidence ManagerScore:<nil> ManagerComment: FinalScore:0xc0001e1018 CreatedAt:2026-08-20 08:47:38.153848 +0000 UTC UpdatedAt:2026-08-20 08:47:38.153848 +0000 UTC}
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.06s)
    review_concurrency_test.go:98: manager review was lost: &{ID:5b434c84-5763-4a49-af55-71abcddafc1f ObjectiveID:b4d8f244-5b4a-4af5-b717-5c211f6fe8f0 SelfScore:0xc0000139b8 SelfComment:self evidence ManagerScore:<nil> ManagerComment: FinalScore:0xc0000139c8 CreatedAt:2026-08-20 08:47:38.215888 +0000 UTC UpdatedAt:2026-08-20 08:47:38.215889 +0000 UTC}
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.06s)
    review_concurrency_test.go:95: self review was lost: &{ID:4af763df-8c49-4353-9716-293dd47b35ef ObjectiveID:dcf839ac-13f2-41cc-8034-8ed336a53303 SelfScore:<nil> SelfComment: ManagerScore:0xc00012c228 ManagerComment:manager evidence FinalScore:0xc00012c238 CreatedAt:2026-08-20 08:47:38.278347 +0000 UTC UpdatedAt:2026-08-20 08:47:38.278348 +0000 UTC}
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.06s)
    review_concurrency_test.go:98: manager review was lost: &{ID:4696caea-3169-4ecc-a85e-61bc3b91b65f ObjectiveID:2e682799-765e-4c42-b03d-92aabcf6a1ff SelfScore:0xc000192858 SelfComment:self evidence ManagerScore:<nil> ManagerComment: FinalScore:0xc000192868 CreatedAt:2026-08-20 08:47:38.34063 +0000 UTC UpdatedAt:2026-08-20 08:47:38.34063 +0000 UTC}
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.06s)
    review_concurrency_test.go:98: manager review was lost: &{ID:f9a43554-5eab-40e4-b7fb-cbc47846d3a9 ObjectiveID:0703d75a-89f7-4638-8aef-8391b5c401ff SelfScore:0xc000212b28 SelfComment:self evidence ManagerScore:<nil> ManagerComment: FinalScore:0xc000212b38 CreatedAt:2026-08-20 08:47:38.402998 +0000 UTC UpdatedAt:2026-08-20 08:47:38.402999 +0000 UTC}
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.06s)
    review_concurrency_test.go:98: manager review was lost: &{ID:2760d653-12be-4660-8292-379409e0c070 ObjectiveID:c6510db0-55f2-4459-a144-28e821cc174f SelfScore:0xc0000e2308 SelfComment:self evidence ManagerScore:<nil> ManagerComment: FinalScore:0xc0000e2318 CreatedAt:2026-08-20 08:47:38.465416 +0000 UTC UpdatedAt:2026-08-20 08:47:38.465417 +0000 UTC}
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.06s)
    review_concurrency_test.go:95: self review was lost: &{ID:a7fed787-22a7-4a30-8cb9-c187aa69c3cd ObjectiveID:64798015-1d0e-42bf-a671-22c4cd9130a0 SelfScore:<nil> SelfComment: ManagerScore:0xc0000df4b8 ManagerComment:manager evidence FinalScore:0xc0000df4c8 CreatedAt:2026-08-20 08:47:38.527702 +0000 UTC UpdatedAt:2026-08-20 08:47:38.527703 +0000 UTC}
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.06s)
    review_concurrency_test.go:98: manager review was lost: &{ID:6fd6af0f-698d-48f1-8683-56dc99b6f6d4 ObjectiveID:107e2b2a-b11d-4d4d-9d6f-0a705cdf8078 SelfScore:0xc000310848 SelfComment:self evidence ManagerScore:<nil> ManagerComment: FinalScore:0xc000310858 CreatedAt:2026-08-20 08:47:38.589995 +0000 UTC UpdatedAt:2026-08-20 08:47:38.589995 +0000 UTC}
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.06s)
    review_concurrency_test.go:95: self review was lost: &{ID:9788de14-8b83-4725-b323-ef1a726ca29e ObjectiveID:b7dbedec-cede-44d3-84c3-1ce5486fb217 SelfScore:<nil> SelfComment: ManagerScore:0xc00031ce38 ManagerComment:manager evidence FinalScore:0xc00031ce48 CreatedAt:2026-08-20 08:47:38.652158 +0000 UTC UpdatedAt:2026-08-20 08:47:38.652158 +0000 UTC}
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.06s)
    review_concurrency_test.go:98: manager review was lost: &{ID:8ebd20f1-31f5-42df-b58c-f01d5b39d972 ObjectiveID:21581087-6a81-4be7-b085-e506487dcd8f SelfScore:0xc000115978 SelfComment:self evidence ManagerScore:<nil> ManagerComment: FinalScore:0xc000115988 CreatedAt:2026-08-20 08:47:38.71472 +0000 UTC UpdatedAt:2026-08-20 08:47:38.714721 +0000 UTC}
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.06s)
    review_concurrency_test.go:95: self review was lost: &{ID:e0fa471c-ca3e-459d-bc48-17b03dd92267 ObjectiveID:ac30cd49-0d53-435d-8f6f-41c8d4a7491a SelfScore:<nil> SelfComment: ManagerScore:0xc0002599f8 ManagerComment:manager evidence FinalScore:0xc000259a08 CreatedAt:2026-08-20 08:47:38.777344 +0000 UTC UpdatedAt:2026-08-20 08:47:38.777345 +0000 UTC}
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.06s)
    review_concurrency_test.go:98: manager review was lost: &{ID:286748ae-356b-4413-ae23-d6381f71faad ObjectiveID:f06c66ab-7e27-4cf2-a0e4-843f35e3f612 SelfScore:0xc000299828 SelfComment:self evidence ManagerScore:<nil> ManagerComment: FinalScore:0xc000299838 CreatedAt:2026-08-20 08:47:38.840132 +0000 UTC UpdatedAt:2026-08-20 08:47:38.840133 +0000 UTC}
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.06s)
    review_concurrency_test.go:98: manager review was lost: &{ID:1bf8d2a7-d6b5-4e23-ac7b-afc08575b3e5 ObjectiveID:ad431f5c-7b7b-4708-afe3-9ee03cc0c44f SelfScore:0xc0002e4228 SelfComment:self evidence ManagerScore:<nil> ManagerComment: FinalScore:0xc0002e4238 CreatedAt:2026-08-20 08:47:38.90286 +0000 UTC UpdatedAt:2026-08-20 08:47:38.90286 +0000 UTC}
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.06s)
    review_concurrency_test.go:98: manager review was lost: &{ID:91686d3b-9814-45bc-8f7d-054e8e685a24 ObjectiveID:a4c6c0d7-3fb4-451f-8a52-4e9fb00deff7 SelfScore:0xc000468888 SelfComment:self evidence ManagerScore:<nil> ManagerComment: FinalScore:0xc000468898 CreatedAt:2026-08-20 08:47:38.965376 +0000 UTC UpdatedAt:2026-08-20 08:47:38.965376 +0000 UTC}
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.06s)
    review_concurrency_test.go:95: self review was lost: &{ID:00097290-b9bb-4dd1-b4db-8a0281b8d4eb ObjectiveID:79b820c4-25bb-4ff7-990f-bdcabd5e1934 SelfScore:<nil> SelfComment: ManagerScore:0xc00030d1a8 ManagerComment:manager evidence FinalScore:0xc00030d1b8 CreatedAt:2026-08-20 08:47:39.027816 +0000 UTC UpdatedAt:2026-08-20 08:47:39.027816 +0000 UTC}
--- FAIL: TestConcurrentReviewSubmissionsPreserveBothScores (0.06s)
    review_concurrency_test.go:95: self review was lost: &{ID:c52f34d1-c080-4982-8276-be112f83af05 ObjectiveID:6c2e440b-22a3-4eee-ba5f-b55034917eb6 SelfScore:<nil> SelfComment: ManagerScore:0xc0003d9b18 ManagerComment:manager evidence FinalScore:0xc0003d9b28 CreatedAt:2026-08-20 08:47:39.090506 +0000 UTC UpdatedAt:2026-08-20 08:47:39.090507 +0000 UTC}
FAIL
FAIL	company-okr-system/internal/service	1.877s
FAIL
```
