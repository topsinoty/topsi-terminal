$version: "2"

namespace os.display

use os.types#Interrupted
use os.types#ProcessId
use os.types#Rejected
use os.types#Surface

/// What a window application draws through and reads its events from, as a client of a display server does. The caller's process decides which window it uses: the first call of Draw, Recall or Next from a process without a window opens one for it, with the module it was spawned from as the application, focused on top under a fresh stable key, and queues shown for it. Every operation is refused with DENIED for a caller that policy does not allow.
service Display {
    version: "0.7.0"
    operations: [
        Draw
        Recall
        Next
        Send
    ]
    errors: [
        Rejected
        Interrupted
    ]
}

/// Replace what the caller's window holds, commit it with the session and show it. Nothing is shown when the commit is refused, and a commit that cannot be shown still stands.
@idempotent
operation Draw {
    input := {
        @required
        surface: Surface
    }
}

/// Return what the caller's window last held, or nothing for a new window.
@readonly
operation Recall {
    output := {
        surface: Surface
    }
}

/// Wait for the next event of the caller's window and return it. Events come in the order they were sent, and none is lost while the window is open.
operation Next {
    output := {
        @required
        event: Event
    }
}

/// Queue an event for the window of a process, which its next call to Next returns. Waiting says whether the process was waiting in Next, so the event reached it at once; one that was not is busy. Only the display manager is allowed to send. Refused with MISSING for a process without a window.
operation Send {
    input := {
        @required
        process: ProcessId

        @required
        event: Event
    }

    output := {
        @required
        waiting: Boolean
    }
}

/// What happened to a window.
union Event {
    /// The window is open and should draw. Recall returns what it last showed.
    shown: Unit

    /// The text of the window's field, as typed so far or as entered.
    input: Typed

    /// The window was closed. The application should return from Program.Run.
    closed: Unit
}

structure Typed {
    @required
    text: String

    @required
    entered: Boolean
}
