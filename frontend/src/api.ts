import type { Booking, Event } from "./types";

type ApiError = {
  error?: string;
  message: string;
};

async function apiFetch<T>(path: string, init: RequestInit & { userId?: string } = {}): Promise<T> {
  const { userId, ...rest } = init;
  const headers = new Headers(rest.headers);
  if (userId) headers.set("x-user-id", userId);
  rest.headers = headers;

  const res = await fetch(path, rest);
  const text = await res.text();
  const data = text ? safeJson(text) : null;

  if (!res.ok) {
    const msg = (data as ApiError | null)?.message || `Request failed (${res.status})`;
    const err: any = new Error(msg);
    err.status = res.status;
    err.data = data;
    throw err;
  }

  return (data ?? {}) as T;
}

function safeJson(text: string) {
  try {
    return JSON.parse(text);
  } catch {
    return null;
  }
}

export async function getEvents(): Promise<Event[]> {
  const data: any = await apiFetch("/api/events");
  return Array.isArray(data) ? data : data.events;
}

export async function getMyBookings(userId: string): Promise<Booking[]> {
  const data: any = await apiFetch("/api/me/bookings", { userId });
  return Array.isArray(data) ? data : data.bookings;
}

export async function bookEvent(eventId: string, userId: string): Promise<{ bookingId: string; eventId: string }> {
  return apiFetch(`/api/events/${eventId}/book`, {
    method: "POST",
    userId,
    headers: { "content-type": "application/json" },
    body: JSON.stringify({}),
  });
}

export async function cancelBooking(
  bookingId: string,
  userId: string
): Promise<{ bookingId: string; eventId: string }> {
  return apiFetch(`/api/bookings/${bookingId}/cancel`, {
    method: "POST",
    userId,
    headers: { "content-type": "application/json" },
    body: JSON.stringify({}),
  });
}

