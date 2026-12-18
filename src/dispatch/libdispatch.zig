const qtc = @import("qt6c");

/// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
pub const main_thread = struct {
    /// Auto execution in main thread (thread-safe)
    ///
    /// If the signal is in the same thread as the receiver, this will be
    /// the same as a synchronous call in the calling thread.
    ///
    /// If the signal is in a different thread, this will be the same as
    /// `async`.
    ///
    /// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
    ///
    /// ## Parameters:
    ///
    /// ` callback: *const fn (arg: ?*anyopaque) callconv(.c) void `
    ///
    /// ` arg: ?*anyopaque `
    ///
    pub fn exec(callback: *const fn (?*anyopaque) callconv(.c) void, arg: ?*anyopaque) void {
        qtc.Dispatch_Exec(null, @bitCast(@intFromPtr(callback)), @ptrCast(arg));
    }

    /// Non-blocking execution in main thread (thread-safe)
    ///
    /// This runs the callback in the main Qt thread. You should use this
    /// whenever you need to access the main thread from another thread.
    ///
    /// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
    ///
    /// ## Parameters:
    ///
    /// ` callback: *const fn (arg: ?*anyopaque) callconv(.c) void `
    ///
    /// ` arg: ?*anyopaque `
    ///
    pub fn async(callback: *const fn (?*anyopaque) callconv(.c) void, arg: ?*anyopaque) void {
        qtc.Dispatch_Async(null, @bitCast(@intFromPtr(callback)), @ptrCast(arg));
    }

    /// Blocking execution in main thread (thread-safe)
    ///
    /// This runs the callback in the main Qt thread. You should use this
    /// whenever you need to access the main thread from the caller's
    /// thread in a synchronous manner from the caller's thread.
    ///
    /// Be careful with this, as it will block the main thread until the
    /// callback is finished. This has the risk of freezing the GUI or
    /// even causing potential deadlocks. If the slot function in the
    /// receiver tries to send a signal back to the emitting thread using
    /// a `BlockingQueuedConnection`, a deadlock can occur.
    ///
    /// This should only be used when you absolutely need to ensure
    /// synchronous execution of the callback.
    ///
    /// This is not recommended for most cases.
    ///
    /// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
    ///
    /// ## Parameters:
    ///
    /// ` callback: *const fn (arg: ?*anyopaque) callconv(.c) void `
    ///
    /// ` arg: ?*anyopaque `
    ///
    pub fn sync(callback: *const fn (?*anyopaque) callconv(.c) void, arg: ?*anyopaque) void {
        qtc.Dispatch_Sync(null, @bitCast(@intFromPtr(callback)), @ptrCast(arg));
    }

    /// Auto execution in main thread (thread-safe)
    ///
    /// If the signal is in the same thread as the receiver, this will be
    /// the same as a synchronous call in the calling thread.
    ///
    /// If the signal is in a different thread, this will be the same as
    /// `async`.
    ///
    /// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
    ///
    /// ## Parameters:
    ///
    /// ` callback: *const fn (arg1: ?*anyopaque, arg2: ?*anyopaque) callconv(.c) void `
    ///
    /// ` arg1: ?*anyopaque `
    ///
    /// ` arg2: ?*anyopaque `
    ///
    pub fn exec2(callback: *const fn (?*anyopaque, ?*anyopaque) callconv(.c) void, arg1: ?*anyopaque, arg2: ?*anyopaque) void {
        qtc.Dispatch_Exec2(null, @bitCast(@intFromPtr(callback)), @ptrCast(arg1), @ptrCast(arg2));
    }

    /// Non-blocking execution in main thread (thread-safe)
    ///
    /// This runs the callback in the main Qt thread. You should use this
    /// whenever you need to access the main thread from another thread.
    ///
    /// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
    ///
    /// ## Parameters:
    ///
    /// ` callback: *const fn (arg1: ?*anyopaque, arg2: ?*anyopaque) callconv(.c) void `
    ///
    /// ` arg1: ?*anyopaque `
    ///
    /// ` arg2: ?*anyopaque `
    ///
    pub fn async2(callback: *const fn (?*anyopaque, ?*anyopaque) callconv(.c) void, arg1: ?*anyopaque, arg2: ?*anyopaque) void {
        qtc.Dispatch_Async2(null, @bitCast(@intFromPtr(callback)), @ptrCast(arg1), @ptrCast(arg2));
    }

    /// Blocking execution in main thread (thread-safe)
    ///
    /// This runs the callback in the main Qt thread. You should use this
    /// whenever you need to access the main thread from the caller's
    /// thread in a synchronous manner from the caller's thread.
    ///
    /// Be careful with this, as it will block the main thread until the
    /// callback is finished. This has the risk of freezing the GUI or
    /// even causing potential deadlocks. If the slot function in the
    /// receiver tries to send a signal back to the emitting thread using
    /// a `BlockingQueuedConnection`, a deadlock can occur.
    ///
    /// This should only be used when you absolutely need to ensure
    /// synchronous execution of the callback.
    ///
    /// This is not recommended for most cases.
    ///
    /// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
    ///
    /// ## Parameters:
    ///
    /// ` callback: *const fn (arg1: ?*anyopaque, arg2: ?*anyopaque) callconv(.c) void `
    ///
    /// ` arg1: ?*anyopaque `
    ///
    /// ` arg2: ?*anyopaque `
    ///
    pub fn sync2(callback: *const fn (?*anyopaque, ?*anyopaque) callconv(.c) void, arg1: ?*anyopaque, arg2: ?*anyopaque) void {
        qtc.Dispatch_Sync2(null, @bitCast(@intFromPtr(callback)), @ptrCast(arg1), @ptrCast(arg2));
    }

    /// Auto execution in main thread (thread-safe)
    ///
    /// If the signal is in the same thread as the receiver, this will be
    /// the same as a synchronous call in the calling thread.
    ///
    /// If the signal is in a different thread, this will be the same as
    /// `async`.
    ///
    /// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
    ///
    /// ## Parameters:
    ///
    /// ` callback: *const fn (arg1: ?*anyopaque, arg2: ?*anyopaque, arg3: ?*anyopaque) callconv(.c) void `
    ///
    /// ` arg1: ?*anyopaque `
    ///
    /// ` arg2: ?*anyopaque `
    ///
    /// ` arg3: ?*anyopaque `
    ///
    pub fn exec3(callback: *const fn (?*anyopaque, ?*anyopaque, ?*anyopaque) callconv(.c) void, arg1: ?*anyopaque, arg2: ?*anyopaque, arg3: ?*anyopaque) void {
        qtc.Dispatch_Exec3(null, @bitCast(@intFromPtr(callback)), @ptrCast(arg1), @ptrCast(arg2), @ptrCast(arg3));
    }

    /// Non-blocking execution in main thread (thread-safe)
    ///
    /// This runs the callback in the main Qt thread. You should use this
    /// whenever you need to access the main thread from another thread.
    ///
    /// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
    ///
    /// ## Parameters:
    ///
    /// ` callback: *const fn (arg1: ?*anyopaque, arg2: ?*anyopaque, arg3: ?*anyopaque) callconv(.c) void `
    ///
    /// ` arg1: ?*anyopaque `
    ///
    /// ` arg2: ?*anyopaque `
    ///
    /// ` arg3: ?*anyopaque `
    ///
    pub fn async3(callback: *const fn (?*anyopaque, ?*anyopaque, ?*anyopaque) callconv(.c) void, arg1: ?*anyopaque, arg2: ?*anyopaque, arg3: ?*anyopaque) void {
        qtc.Dispatch_Async3(null, @bitCast(@intFromPtr(callback)), @ptrCast(arg1), @ptrCast(arg2), @ptrCast(arg3));
    }

    /// Blocking execution in main thread (thread-safe)
    ///
    /// This runs the callback in the main Qt thread. You should use this
    /// whenever you need to access the main thread from the caller's
    /// thread in a synchronous manner from the caller's thread.
    ///
    /// Be careful with this, as it will block the main thread until the
    /// callback is finished. This has the risk of freezing the GUI or
    /// even causing potential deadlocks. If the slot function in the
    /// receiver tries to send a signal back to the emitting thread using
    /// a `BlockingQueuedConnection`, a deadlock can occur.
    ///
    /// This should only be used when you absolutely need to ensure
    /// synchronous execution of the callback.
    ///
    /// This is not recommended for most cases.
    ///
    /// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
    ///
    /// ## Parameters:
    ///
    /// ` callback: *const fn (arg1: ?*anyopaque, arg2: ?*anyopaque, arg3: ?*anyopaque) callconv(.c) void `
    ///
    /// ` arg1: ?*anyopaque `
    ///
    /// ` arg2: ?*anyopaque `
    ///
    /// ` arg3: ?*anyopaque `
    ///
    pub fn sync3(callback: *const fn (?*anyopaque, ?*anyopaque, ?*anyopaque) callconv(.c) void, arg1: ?*anyopaque, arg2: ?*anyopaque, arg3: ?*anyopaque) void {
        qtc.Dispatch_Sync3(null, @bitCast(@intFromPtr(callback)), @ptrCast(arg1), @ptrCast(arg2), @ptrCast(arg3));
    }
};

/// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
pub const dispatch = struct {
    /// Auto execution in the context object's thread (thread-safe)
    ///
    /// If the signal is in the same thread as the receiver, this will be
    /// the same as a synchronous call in the calling thread.
    ///
    /// If the signal is in a different thread, this will be the same as
    /// `async`.
    ///
    /// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
    ///
    /// ## Parameters:
    ///
    /// ` context: QObject `
    ///
    /// ` callback: *const fn (arg: ?*anyopaque) callconv(.c) void `
    ///
    /// ` arg: ?*anyopaque `
    ///
    pub fn exec(context: anytype, callback: *const fn (?*anyopaque) callconv(.c) void, arg: ?*anyopaque) void {
        comptime _ = @TypeOf(context)._is_QObject;
        qtc.Dispatch_Exec(@ptrCast(context.ptr), @bitCast(@intFromPtr(callback)), @ptrCast(arg));
    }

    /// Non-blocking execution in the context object's thread (thread-safe)
    ///
    /// This runs the callback in the context object's thread. You should use
    /// this whenever you need to ensure execution on the same thread as the
    /// object.
    ///
    /// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
    ///
    /// ## Parameters:
    ///
    /// ` context: QObject `
    ///
    /// ` callback: *const fn (arg: ?*anyopaque) callconv(.c) void `
    ///
    /// ` arg: ?*anyopaque `
    ///
    pub fn async(context: anytype, callback: *const fn (?*anyopaque) callconv(.c) void, arg: ?*anyopaque) void {
        comptime _ = @TypeOf(context)._is_QObject;
        qtc.Dispatch_Async(@ptrCast(context.ptr), @bitCast(@intFromPtr(callback)), @ptrCast(arg));
    }

    /// Blocking execution in the context object's thread (thread-safe)
    ///
    /// This runs the callback in the context object's thread. You should
    /// use this whenever you need to access the context object from
    /// another thread in a synchronous manner from the caller's thread.
    ///
    /// Be careful with this, as it will block the caller's thread until
    /// the callback is finished. This has the risk of freezing the GUI or
    /// even causing potential deadlocks. If the slot function in the
    /// receiver tries to send a signal back to the emitting thread using
    /// a `BlockingQueuedConnection`, a deadlock can occur.
    ///
    /// This should only be used when you absolutely need to ensure
    /// synchronous execution of the callback.
    ///
    /// This is not recommended for most cases.
    ///
    /// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
    ///
    /// ## Parameters:
    ///
    /// ` context: QObject `
    ///
    /// ` callback: *const fn (arg: ?*anyopaque) callconv(.c) void `
    ///
    /// ` arg: ?*anyopaque `
    ///
    pub fn sync(context: anytype, callback: *const fn (?*anyopaque) callconv(.c) void, arg: ?*anyopaque) void {
        comptime _ = @TypeOf(context)._is_QObject;
        qtc.Dispatch_Sync(@ptrCast(context.ptr), @bitCast(@intFromPtr(callback)), @ptrCast(arg));
    }

    /// Auto execution in the context object's thread (thread-safe)
    ///
    /// If the signal is in the same thread as the receiver, this will be
    /// the same as a synchronous call in the calling thread.
    ///
    /// If the signal is in a different thread, this will be the same as
    /// `async`.
    ///
    /// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
    ///
    /// ## Parameters:
    ///
    /// ` context: QObject `
    ///
    /// ` callback: *const fn (arg1: ?*anyopaque, arg2: ?*anyopaque) callconv(.c) void `
    ///
    /// ` arg1: ?*anyopaque `
    ///
    /// ` arg2: ?*anyopaque `
    ///
    pub fn exec2(context: anytype, callback: *const fn (?*anyopaque, ?*anyopaque) callconv(.c) void, arg1: ?*anyopaque, arg2: ?*anyopaque) void {
        comptime _ = @TypeOf(context)._is_QObject;
        qtc.Dispatch_Exec2(@ptrCast(context.ptr), @bitCast(@intFromPtr(callback)), @ptrCast(arg1), @ptrCast(arg2));
    }

    /// Non-blocking execution in the context object's thread (thread-safe)
    ///
    /// This runs the callback in the context object's thread. You should use
    /// this whenever you need to ensure execution on the same thread as the
    /// object.
    ///
    /// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
    ///
    /// ## Parameters:
    ///
    /// ` context: QObject `
    ///
    /// ` callback: *const fn (arg1: ?*anyopaque, arg2: ?*anyopaque) callconv(.c) void `
    ///
    /// ` arg1: ?*anyopaque `
    ///
    /// ` arg2: ?*anyopaque `
    ///
    pub fn async2(context: anytype, callback: *const fn (?*anyopaque, ?*anyopaque) callconv(.c) void, arg1: ?*anyopaque, arg2: ?*anyopaque) void {
        comptime _ = @TypeOf(context)._is_QObject;
        qtc.Dispatch_Async2(@ptrCast(context.ptr), @bitCast(@intFromPtr(callback)), @ptrCast(arg1), @ptrCast(arg2));
    }

    /// Blocking execution in the context object's thread (thread-safe)
    ///
    /// This runs the callback in the context object's thread. You should
    /// use this whenever you need to access the context object from
    /// another thread in a synchronous manner from the caller's thread.
    ///
    /// Be careful with this, as it will block the caller's thread until
    /// the callback is finished. This has the risk of freezing the GUI or
    /// even causing potential deadlocks. If the slot function in the
    /// receiver tries to send a signal back to the emitting thread using
    /// a `BlockingQueuedConnection`, a deadlock can occur.
    ///
    /// This should only be used when you absolutely need to ensure
    /// synchronous execution of the callback.
    ///
    /// This is not recommended for most cases.
    ///
    /// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
    ///
    /// ## Parameters:
    ///
    /// ` context: QObject `
    ///
    /// ` callback: *const fn (arg1: ?*anyopaque, arg2: ?*anyopaque) callconv(.c) void `
    ///
    /// ` arg1: ?*anyopaque `
    ///
    /// ` arg2: ?*anyopaque `
    ///
    pub fn sync2(context: anytype, callback: *const fn (?*anyopaque, ?*anyopaque) callconv(.c) void, arg1: ?*anyopaque, arg2: ?*anyopaque) void {
        comptime _ = @TypeOf(context)._is_QObject;
        qtc.Dispatch_Sync2(@ptrCast(context.ptr), @bitCast(@intFromPtr(callback)), @ptrCast(arg1), @ptrCast(arg2));
    }

    /// Auto execution in the context object's thread (thread-safe)
    ///
    /// If the signal is in the same thread as the receiver, this will be
    /// the same as a synchronous call in the calling thread.
    ///
    /// If the signal is in a different thread, this will be the same as
    /// `async`.
    ///
    /// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
    ///
    /// ## Parameters:
    ///
    /// ` context: QObject `
    ///
    /// ` callback: *const fn (arg1: ?*anyopaque, arg2: ?*anyopaque, arg3: ?*anyopaque) callconv(.c) void `
    ///
    /// ` arg1: ?*anyopaque `
    ///
    /// ` arg2: ?*anyopaque `
    ///
    /// ` arg3: ?*anyopaque `
    ///
    pub fn exec3(context: anytype, callback: *const fn (?*anyopaque, ?*anyopaque, ?*anyopaque) callconv(.c) void, arg1: ?*anyopaque, arg2: ?*anyopaque, arg3: ?*anyopaque) void {
        comptime _ = @TypeOf(context)._is_QObject;
        qtc.Dispatch_Exec3(@ptrCast(context.ptr), @bitCast(@intFromPtr(callback)), @ptrCast(arg1), @ptrCast(arg2), @ptrCast(arg3));
    }

    /// Non-blocking execution in the context object's thread (thread-safe)
    ///
    /// This runs the callback in the context object's thread. You should use
    /// this whenever you need to ensure execution on the same thread as the
    /// object.
    ///
    /// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
    ///
    /// ## Parameters:
    ///
    /// ` context: QObject `
    ///
    /// ` callback: *const fn (arg1: ?*anyopaque, arg2: ?*anyopaque, arg3: ?*anyopaque) callconv(.c) void `
    ///
    /// ` arg1: ?*anyopaque `
    ///
    /// ` arg2: ?*anyopaque `
    ///
    /// ` arg3: ?*anyopaque `
    ///
    pub fn async3(context: anytype, callback: *const fn (?*anyopaque, ?*anyopaque, ?*anyopaque) callconv(.c) void, arg1: ?*anyopaque, arg2: ?*anyopaque, arg3: ?*anyopaque) void {
        comptime _ = @TypeOf(context)._is_QObject;
        qtc.Dispatch_Async3(@ptrCast(context.ptr), @bitCast(@intFromPtr(callback)), @ptrCast(arg1), @ptrCast(arg2), @ptrCast(arg3));
    }

    /// Blocking execution in the context object's thread (thread-safe)
    ///
    /// This runs the callback in the context object's thread. You should
    /// use this whenever you need to access the context object from
    /// another thread in a synchronous manner from the caller's thread.
    ///
    /// Be careful with this, as it will block the caller's thread until
    /// the callback is finished. This has the risk of freezing the GUI or
    /// even causing potential deadlocks. If the slot function in the
    /// receiver tries to send a signal back to the emitting thread using
    /// a `BlockingQueuedConnection`, a deadlock can occur.
    ///
    /// This should only be used when you absolutely need to ensure
    /// synchronous execution of the callback.
    ///
    /// This is not recommended for most cases.
    ///
    /// ### [Upstream resources](https://doc.qt.io/qt-6/threads-qobject.html)
    ///
    /// ## Parameters:
    ///
    /// ` context: QObject `
    ///
    /// ` callback: *const fn (arg1: ?*anyopaque, arg2: ?*anyopaque, arg3: ?*anyopaque) callconv(.c) void `
    ///
    /// ` arg1: ?*anyopaque `
    ///
    /// ` arg2: ?*anyopaque `
    ///
    /// ` arg3: ?*anyopaque `
    ///
    pub fn sync3(context: anytype, callback: *const fn (?*anyopaque, ?*anyopaque, ?*anyopaque) callconv(.c) void, arg1: ?*anyopaque, arg2: ?*anyopaque, arg3: ?*anyopaque) void {
        comptime _ = @TypeOf(context)._is_QObject;
        qtc.Dispatch_Sync3(@ptrCast(context.ptr), @bitCast(@intFromPtr(callback)), @ptrCast(arg1), @ptrCast(arg2), @ptrCast(arg3));
    }
};
