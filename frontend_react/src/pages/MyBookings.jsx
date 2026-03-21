import React, { useEffect, useState, useContext } from 'react';
import { UserContext } from '../App';
import { API_BASE } from '../api';

export default function MyBookings() {
  const { user } = useContext(UserContext);
  const [bookings, setBookings] = useState([]);
  const [events, setEvents] = useState([]);

  const fetchData = async () => {
    const [bookRes, evtRes] = await Promise.all([fetch(`${API_BASE}/bookings?user_id=${user}`), fetch(`${API_BASE}/events`)]);
    if (bookRes.ok) setBookings((await bookRes.json()) || []);
    if (evtRes.ok) setEvents((await evtRes.json()) || []);
  };

  useEffect(() => { fetchData(); }, [user]);

  const cancelBooking = async (id) => {
    await fetch(`${API_BASE}/bookings/${id}/cancel`, { method: 'POST' });
    fetchData(); // Instantly re-fetch
  };

  const activeBookings = bookings.filter(b => b.status === 'confirmed');

  return (
    <div className="page">
      <h2>My Bookings <small style={{color: '#666'}}>({user.toUpperCase()})</small></h2>
      <div className="list">
        {activeBookings.length === 0 ? <p>No active bookings found.</p> : activeBookings.map(b => {
          const evt = events.find(e => e.id === b.event_id) || { name: 'Unknown Event' };
          return (
            <div key={b.id} className="list-item card">
              <div><h4>{evt.name}</h4><p>Booking ID: <small>{b.id}</small></p><p>Seats: <strong>{b.seats ? b.seats.join(', ') : 'None'}</strong></p></div>
              <button onClick={() => cancelBooking(b.id)} className="btn btn-danger">Cancel</button>
            </div>
          );
        })}
      </div>
    </div>
  );
}