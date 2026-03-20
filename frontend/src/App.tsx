import React, { useEffect, useMemo, useState } from "react";
import type { Booking, Event } from "./types";
import { bookEvent, cancelBooking, getEvents, getMyBookings } from "./api";

type Banner = { kind: "ok" | "error"; message: string } | null;

export default function App() {
  const [userId, setUserId] = useState("u1");

  const [events, setEvents] = useState<Event[]>([]);
  const [myBookings, setMyBookings] = useState<Booking[]>([]);

  const [backendAvailable, setBackendAvailable] = useState(true);

  const [eventsLoading, setEventsLoading] = useState(true);
  const [bookingsLoading, setBookingsLoading] = useState(true);

  const [busyEventIds, setBusyEventIds] = useState<Record<string, boolean>>({});
  const [busyBookingIds, setBusyBookingIds] = useState<Record<string, boolean>>({});
  const [banner, setBanner] = useState<Banner>(null);

  const mockEvents: Event[] = useMemo(
    () => [
      { id: "00000000-0000-0000-0000-000000000001", name: "GoConf 2026", capacity: 5, bookedCount: 0, remainingSpots: 5 },
      { id: "00000000-0000-0000-0000-000000000002", name: "React Summit", capacity: 3, bookedCount: 0, remainingSpots: 3 }
    ],
    []
  );

  const eventById = useMemo(() => {
    const m = new Map<string, Event>();
    for (const e of events) m.set(e.id, e);
    return m;
  }, [events]);

  async function refreshAll() {
    setEventsLoading(true);
    setBookingsLoading(true);
    setBanner(null);
    try {
      const [ev, bk] = await Promise.all([getEvents(), getMyBookings(userId)]);
      setEvents(ev);
      setMyBookings(bk);
      setBackendAvailable(true);
    } catch (e: any) {
      // UI-first fallback: allow you to view/click the UI even if backend isn't running.
      setBackendAvailable(false);
      setEvents(mockEvents);
      setMyBookings([]);
      setBanner({
        kind: "error",
        message: e?.message
          ? `Backend not reachable. Showing sample data. (${e.message})`
          : "Backend not reachable. Showing sample data."
      });
    } finally {
      setEventsLoading(false);
      setBookingsLoading(false);
    }
  }

  useEffect(() => {
    refreshAll();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [userId]);

  async function onBook(eventId: string) {
    const e = eventById.get(eventId);
    if (!e) return;
    if (e.remainingSpots <= 0) {
      setBanner({ kind: "error", message: "Sold out" });
      return;
    }
    if (busyEventIds[eventId]) return;

    setBusyEventIds((p) => ({ ...p, [eventId]: true }));
    setBanner(null);

    try {
      if (!backendAvailable) {
        const bookingId = crypto.randomUUID();
        setEvents((prev) =>
          prev.map((x) =>
            x.id !== eventId
              ? x
              : { ...x, bookedCount: x.bookedCount + 1, remainingSpots: Math.max(0, x.remainingSpots - 1) }
          )
        );
        setMyBookings((prev) => [{ id: bookingId, eventId: eventId, status: "HELD" }, ...prev]);
        setBanner({ kind: "ok", message: `Booked (UI demo). BookingId: ${bookingId}` });
        return;
      }

      const res = await bookEvent(eventId, userId);

      // Optimistic update
      setEvents((prev) =>
        prev.map((x) =>
          x.id !== eventId
            ? x
            : { ...x, bookedCount: x.bookedCount + 1, remainingSpots: Math.max(0, x.remainingSpots - 1) }
        )
      );

      setMyBookings((prev) => [{ id: res.bookingId, eventId: res.eventId, status: "HELD" }, ...prev]);
      setBanner({ kind: "ok", message: `Booked. BookingId: ${res.bookingId}` });
      await refreshAll();
    } catch (err: any) {
      const msg = err?.message || "Booking failed";
      setBanner({ kind: "error", message: msg.toLowerCase().includes("sold") ? "Sold out" : msg });
    } finally {
      setBusyEventIds((p) => ({ ...p, [eventId]: false }));
    }
  }

  async function onCancel(bookingId: string) {
    const b = myBookings.find((x) => x.id === bookingId);
    if (!b) return;
    if (busyBookingIds[bookingId]) return;

    setBusyBookingIds((p) => ({ ...p, [bookingId]: true }));
    setBanner(null);

    try {
      if (!backendAvailable) {
        const eventId = b.eventId;
        setEvents((prev) =>
          prev.map((x) =>
            x.id !== eventId
              ? x
              : { ...x, bookedCount: Math.max(0, x.bookedCount - 1), remainingSpots: x.remainingSpots + 1 }
          )
        );
        setMyBookings((prev) => prev.filter((x) => x.id !== bookingId));
        setBanner({ kind: "ok", message: `Cancelled booking (UI demo): ${bookingId}` });
        return;
      }

      const res = await cancelBooking(bookingId, userId);

      setEvents((prev) =>
        prev.map((x) =>
          x.id !== res.eventId
            ? x
            : { ...x, bookedCount: Math.max(0, x.bookedCount - 1), remainingSpots: x.remainingSpots + 1 }
        )
      );
      setMyBookings((prev) => prev.filter((x) => x.id !== bookingId));
      setBanner({ kind: "ok", message: `Cancelled booking: ${bookingId}` });
      await refreshAll();
    } catch (err: any) {
      setBanner({ kind: "error", message: err?.message || "Cancel failed" });
    } finally {
      setBusyBookingIds((p) => ({ ...p, [bookingId]: false }));
    }
  }

  return (
    <div className="container">
      <div className="card">
        <div className="row" style={{ justifyContent: "space-between" }}>
          <div>
            <div style={{ fontWeight: 800, fontSize: 18 }}>Event Booking</div>
            <div className="small" style={{ marginTop: 4 }}>
              Demo auth: backend reads `x-user-id` from this input.
            </div>
          </div>
          <div className="row">
            <input value={userId} onChange={(e) => setUserId(e.target.value)} style={{ width: 140 }} />
          </div>
        </div>
        {banner && (
          <div style={{ marginTop: 10 }} className={banner.kind === "error" ? "error" : "ok"}>
            {banner.message}
          </div>
        )}
        {!backendAvailable && (
          <div className="small" style={{ marginTop: 8, opacity: 0.95 }}>
            Running in UI demo mode (backend not reachable).
          </div>
        )}
      </div>

      <div className="grid">
        <div>
          <div className="card">
            <div style={{ fontWeight: 800, marginBottom: 10 }}>Events</div>
            {eventsLoading ? (
              <div className="small">Loading events...</div>
            ) : events.length === 0 ? (
              <div className="small">No events available</div>
            ) : (
              events.map((e) => (
                <div key={e.id} className="card" style={{ marginTop: 12 }}>
                  <div style={{ fontWeight: 800 }}>{e.name}</div>
                  <div className="small" style={{ marginTop: 6 }}>
                    Capacity: {e.capacity} | Booked: {e.bookedCount} | Remaining: {e.remainingSpots}
                  </div>
                  <div className="row" style={{ marginTop: 12, justifyContent: "space-between" }}>
                    <button
                      onClick={() => onBook(e.id)}
                      disabled={!!busyEventIds[e.id] || e.remainingSpots <= 0}
                      style={{
                        background: e.remainingSpots <= 0 ? "#2a3244" : "#1f6feb",
                      }}
                    >
                      {busyEventIds[e.id] ? "Booking..." : e.remainingSpots <= 0 ? "Sold out" : "Book"}
                    </button>
                    <div className="small">EventId: {e.id}</div>
                  </div>
                </div>
              ))
            )}
          </div>
        </div>

        <div>
          <div className="card">
            <div style={{ fontWeight: 800, marginBottom: 10 }}>My Bookings</div>
            {bookingsLoading ? (
              <div className="small">Loading bookings...</div>
            ) : myBookings.length === 0 ? (
              <div className="small">No bookings yet</div>
            ) : (
              myBookings.map((b) => {
                const ev = eventById.get(b.eventId);
                return (
                  <div key={b.id} className="card" style={{ marginTop: 12 }}>
                    <div style={{ fontWeight: 800 }}>BookingId: {b.id}</div>
                    <div className="small" style={{ marginTop: 6 }}>
                      Event: {ev?.name || b.eventId} | Status: {b.status}
                    </div>
                    <div className="row" style={{ marginTop: 12, justifyContent: "space-between" }}>
                      <button
                        onClick={() => onCancel(b.id)}
                        disabled={!!busyBookingIds[b.id]}
                        style={{ background: "#b91c1c" }}
                      >
                        {busyBookingIds[b.id] ? "Cancelling..." : "Cancel"}
                      </button>
                      <div className="small">Cancel returns remaining spots</div>
                    </div>
                  </div>
                );
              })
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

