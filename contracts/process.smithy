$version: "2"

namespace os.process

use os.types#Amount
use os.types#Arguments
use os.types#Id
use os.types#Ids
use os.types#Interrupted
use os.types#ProcessId
use os.types#Rejected
use os.types#ThreadId

/// The single process interface. Each operation is an ordinary call that the kernel checks against the caller's staged needs.
service Process {
    version: "0.7.0"
    operations: [
        Spawn
        ForkThread
        Resume
        Suspend
        Yield
        Wait
        Inspect
        Kill
        Origin
        Sleep
        Wake
        Defer
        Reply
    ]
    errors: [
        Rejected
        Interrupted
    ]
}

/// Start a process of a staged module as a child of the caller, granted the needs the module was staged with. When the module serves os.program#Program, the kernel calls its Run with the arguments, and the process ends when Run returns unless it serves another service. A process ends with the process that spawned it. Calls to the services it serves wait until it can take them. Refused with MISSING for a module that is not staged, UNSUPPORTED for an image the platform cannot run and EXHAUSTED without a thread left.
operation Spawn {
    input := {
        @required
        module: Id

        @required
        arguments: Arguments
    }

    output := {
        @required
        process: ProcessId

        @required
        thread: ThreadId
    }
}

/// Create a suspended thread at a declared local entry. Refused with MISSING for an unknown process, CLOSED for an ended one and EXHAUSTED above a thread limit.
operation ForkThread {
    input := {
        @required
        process: ProcessId

        @required
        entry: Id
    }

    output := {
        @required
        thread: ThreadId
    }
}

/// Remove the suspension of a process or of one thread without satisfying outstanding waits. Refused with MISSING for an unknown target and CLOSED for an ended one.
@idempotent
operation Resume {
    input := {
        @required
        target: Id
    }
}

/// Preserve the continuation of a process or of one thread and prevent its scheduling. Refused with MISSING for an unknown target and CLOSED for an ended one.
@idempotent
operation Suspend {
    input := {
        @required
        target: Id
    }
}

/// Relinquish the current thread's turn.
operation Yield {}

/// Wait until a process has ended and return how: EXITED with the code and text its Program.Run returned, KILLED or FAULTED. Refused with MISSING for an unknown process and CONFLICT for the caller itself.
@readonly
operation Wait {
    input := {
        @required
        process: ProcessId
    }

    output := {
        @required
        end: End

        code: Integer

        text: String
    }
}

/// Return the current lifecycle state of a process or of one thread. Refused with MISSING for an unknown target.
@readonly
operation Inspect {
    input := {
        @required
        target: Id
    }

    output := {
        @required
        state: State
    }
}

/// Stop all threads and reclaim process-owned resources. Refused with MISSING for an unknown process and CLOSED for an ended one.
operation Kill {
    input := {
        @required
        process: ProcessId
    }
}

/// Return the process whose call the current thread handles, the module it was spawned from, the services that module serves, and the tick the kernel accepted it. The process is platform, serving nothing, for a call the host delivered. Refused with MISSING for a thread that handles no call.
@readonly
operation Origin {
    output := {
        @required
        process: Id

        @required
        module: Id

        @required
        tick: Amount

        @required
        roles: Ids
    }
}

/// Stop scheduling the calling thread until a thread of the same process wakes the key. A Wake that found no thread asleep on the key is kept, once, and the next Sleep on it returns at once.
operation Sleep {
    input := {
        @required
        key: Id
    }
}

/// Make every thread of the calling process asleep on the key eligible again, or keep the wake for the next Sleep on it when none is.
operation Wake {
    input := {
        @required
        key: Id
    }
}

/// Hold back the reply to the call the calling thread is handling, under a key private to the calling process, so the handler can return and the process can take its next call. The kernel ignores what the handler returns and keeps the call open until Reply answers it. Refused with MISSING when the thread handles no call that a caller waits for, such as Program.Run as main or a call the platform delivered, and CONFLICT when the process already holds a call under the key.
operation Defer {
    input := {
        @required
        key: Id
    }
}

/// Answer the call the calling process deferred under the key, with the outcome encoded as the operation's own reply would be. The caller gets exactly this outcome. Refused with MISSING when the process holds no call under the key, which includes one whose caller has ended, and INVALID when the outcome is not an encoded outcome.
operation Reply {
    input := {
        @required
        key: Id

        @required
        outcome: Blob
    }
}

enum State {
    SUSPENDED
    READY
    RUNNING
    WAITING
    ACTIVE
    TERMINATED
}

enum End {
    EXITED
    KILLED
    FAULTED
}
