#pragma once
#ifndef LIBDISPATCH_H
#define LIBDISPATCH_H

#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

#ifndef __cplusplus
typedef struct QObject QObject;
#endif

// Auto
void Dispatch_Exec(QObject* context, intptr_t callback, void* arg);
void Dispatch_Exec2(QObject* context, intptr_t callback, void* arg1, void* arg2);
void Dispatch_Exec3(QObject* context, intptr_t callback, void* arg1, void* arg2, void* arg3);

// Queued
void Dispatch_Async(QObject* context, intptr_t callback, void* arg);
void Dispatch_Async2(QObject* context, intptr_t callback, void* arg1, void* arg2);
void Dispatch_Async3(QObject* context, intptr_t callback, void* arg1, void* arg2, void* arg3);

// Blocking
void Dispatch_Sync(QObject* context, intptr_t callback, void* arg);
void Dispatch_Sync2(QObject* context, intptr_t callback, void* arg1, void* arg2);
void Dispatch_Sync3(QObject* context, intptr_t callback, void* arg1, void* arg2, void* arg3);

#ifdef __cplusplus
}
#endif

#endif
