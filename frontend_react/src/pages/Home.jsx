import React, { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { API_BASE } from '../api';

export default function Home() {
  const [events, setEvents] = useState([]);

  const fetchEvents = async () => {
    const res = await fetch(`${API_BASE}/events`);
    if (res.ok) setEvents(await res.json() || []);
  };

  useEffect(() => { fetchEvents(); }, []);

  const deleteEvent = async (id) => {
    if (!window.confirm('Delete this event and cascade all active bookings?')) return;
    await fetch(`${API_BASE}/events/${id}`, { method: 'DELETE' });
    fetchEvents();
  };

  return (
    <div className="page">
      <h2>Available Events</h2>
      <div className="grid">
        {events.length === 0 ? <p>No events available. Please create one!</p> : events.map(ev => (
          <div key={ev.id} className="card">
            <h3>{ev.name}</h3>
            <p>Timing: {ev.event_date ? new Date(ev.event_date).toLocaleString() : 'N/A'}</p>
            <p className="capacity">Seats Available: <strong>{ev.total_capacity - ev.booked_count} / {ev.total_capacity}</strong></p>
            <div className="card-actions">
              <Link to={`/event/${ev.id}`} className="btn btn-primary">Book Seats</Link>
              <button onClick={() => deleteEvent(ev.id)} className="btn btn-danger">Delete</button>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}