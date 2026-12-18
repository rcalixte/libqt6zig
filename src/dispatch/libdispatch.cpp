#include <QCoreApplication>
#include <QMetaObject>
#include "libdispatch.h"

// Auto
void Dispatch_Exec(QObject* context, intptr_t callback, void* arg) {
    void (*func)(void*) = reinterpret_cast<void (*)(void*)>(callback);
    QObject* ctx = context ? static_cast<QObject*>(context) : qApp;
    QMetaObject::invokeMethod(ctx, [=] { func(arg); }, Qt::AutoConnection);
}

void Dispatch_Exec2(QObject* context, intptr_t callback, void* arg1, void* arg2) {
    void (*func)(void*, void*) = reinterpret_cast<void (*)(void*, void*)>(callback);
    QObject* ctx = context ? static_cast<QObject*>(context) : qApp;
    QMetaObject::invokeMethod(ctx, [=] { func(arg1, arg2); }, Qt::AutoConnection);
}

void Dispatch_Exec3(QObject* context, intptr_t callback, void* arg1, void* arg2, void* arg3) {
    void (*func)(void*, void*, void*) = reinterpret_cast<void (*)(void*, void*, void*)>(callback);
    QObject* ctx = context ? static_cast<QObject*>(context) : qApp;
    QMetaObject::invokeMethod(ctx, [=] { func(arg1, arg2, arg3); }, Qt::AutoConnection);
}

// Queued
void Dispatch_Async(QObject* context, intptr_t callback, void* arg) {
    void (*func)(void*) = reinterpret_cast<void (*)(void*)>(callback);
    QObject* ctx = context ? static_cast<QObject*>(context) : qApp;
    QMetaObject::invokeMethod(ctx, [=] { func(arg); }, Qt::QueuedConnection);
}

void Dispatch_Async2(QObject* context, intptr_t callback, void* arg1, void* arg2) {
    void (*func)(void*, void*) = reinterpret_cast<void (*)(void*, void*)>(callback);
    QObject* ctx = context ? static_cast<QObject*>(context) : qApp;
    QMetaObject::invokeMethod(ctx, [=] { func(arg1, arg2); }, Qt::QueuedConnection);
}

void Dispatch_Async3(QObject* context, intptr_t callback, void* arg1, void* arg2, void* arg3) {
    void (*func)(void*, void*, void*) = reinterpret_cast<void (*)(void*, void*, void*)>(callback);
    QObject* ctx = context ? static_cast<QObject*>(context) : qApp;
    QMetaObject::invokeMethod(ctx, [=] { func(arg1, arg2, arg3); }, Qt::QueuedConnection);
}

// Blocking
void Dispatch_Sync(QObject* context, intptr_t callback, void* arg) {
    void (*func)(void*) = reinterpret_cast<void (*)(void*)>(callback);
    QObject* ctx = context ? static_cast<QObject*>(context) : qApp;
    QMetaObject::invokeMethod(ctx, [=] { func(arg); }, Qt::BlockingQueuedConnection);
}

void Dispatch_Sync2(QObject* context, intptr_t callback, void* arg1, void* arg2) {
    void (*func)(void*, void*) = reinterpret_cast<void (*)(void*, void*)>(callback);
    QObject* ctx = context ? static_cast<QObject*>(context) : qApp;
    QMetaObject::invokeMethod(ctx, [=] { func(arg1, arg2); }, Qt::BlockingQueuedConnection);
}

void Dispatch_Sync3(QObject* context, intptr_t callback, void* arg1, void* arg2, void* arg3) {
    void (*func)(void*, void*, void*) = reinterpret_cast<void (*)(void*, void*, void*)>(callback);
    QObject* ctx = context ? static_cast<QObject*>(context) : qApp;
    QMetaObject::invokeMethod(ctx, [=] { func(arg1, arg2, arg3); }, Qt::BlockingQueuedConnection);
}
