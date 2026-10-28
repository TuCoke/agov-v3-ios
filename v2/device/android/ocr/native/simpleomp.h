// Copyright 2020 Tencent
// SPDX-License-Identifier: BSD-3-Clause

#ifndef NCNN_SIMPLEOMP_H
#define NCNN_SIMPLEOMP_H

#include "platform.h"

// 【本地补的两行】ncnn 的预编包是用 NCNN_SIMPLEOMP=OFF 编的,它的 platform.h 里
// 写死了 #define NCNN_SIMPLEOMP 0 —— 不顶回来的话这个文件会被整个编成空的。
//
// 为什么要用 simpleomp 换掉 LLVM 的 libomp:后者在【应用身份】下初始化 CPU 亲和性时
// 断言失败直接 abort(__kmp_create_affinity_none_places → __kmp_fatal),
// 2026-09-26 小米 12S Pro/HyperOS 实测必崩;而机器被判定"亲和性不可用"时 libomp 会把
// 类型强制改成 affinity_none 再走进那个断言,所以 KMP_AFFINITY=disabled 也躲不掉。
// 同一个库在 Go 内核里没事,因为内核是 shell 身份。
#undef NCNN_SIMPLEOMP
#define NCNN_SIMPLEOMP 1

#if NCNN_SIMPLEOMP

#include <stdint.h>

// This minimal openmp runtime implementation only supports the llvm openmp abi
// and only supports #pragma omp parallel for num_threads(X)

#ifdef __cplusplus
extern "C" {
#endif

NCNN_EXPORT int omp_get_max_threads();

NCNN_EXPORT void omp_set_num_threads(int num_threads);

NCNN_EXPORT int omp_get_dynamic();

NCNN_EXPORT void omp_set_dynamic(int dynamic);

NCNN_EXPORT int omp_get_num_threads();

NCNN_EXPORT int omp_get_thread_num();

NCNN_EXPORT int kmp_get_blocktime();

NCNN_EXPORT void kmp_set_blocktime(int blocktime);

#ifdef __cplusplus
}
#endif

#endif // NCNN_SIMPLEOMP

#endif // NCNN_SIMPLEOMP_H
