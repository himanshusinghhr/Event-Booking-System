import React, { useEffect, useState, useContext } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { UserContext } from '../App';
import { API_BASE } from '../api';

export default function EventBooking() {
  const { id } = useParams();
  const navigate = useNavigate();
  const { user } = useContext(UserContext);
  const [event, setEvent] = useState(null);
  const [seats, setSeats] = useState([]);
  const [selected, setSelected] = useState([]);
  const [error, setError] = useState('');

  const fetchData = async () => {
    const [evtRes, seatsRes] = await Promise.all([fetch(`${API_BASE}/events/${id}`), fetch(`${API_BASE}/events/${id}/seats`)]);
    if (evtRes.ok) setEvent(await evtRes.json());
    if (seatsRes.ok) setSeats(await seatsRes.json());
  };

  useEffect(() => { fetchData(); }, [id]);

  const toggleSeat = (label, status) => {
    if (status === 'booked') return;
    if (selected.includes(label)) setSelected(selected.filter(s => s !== label));
    else setSelected([...selected, label]);
  };

  const handleBook = async () => {
    if (selected.length === 0) return;
    setError('');
    const res = await fetch(`${API_BASE}/events/${id}/book`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ user_id: user, seats: selected })
    });
    if (res.ok) {
      navigate('/my-bookings');
    } else {
      const err = await res.json();
      setError(err.error || err.message || 'Booking failed');
      fetchData(); // Fetch live seats to show what got taken!
      setSelected([]);
    }
  };

  if (!event) return <div className="page">Loading Event...</div>;

  const grid = Array.from({ length: event.rows }, (_, i) => 
    Array.from({ length: event.seats_per_row }, (_, j) => {
      const label = String.fromCharCode(65 + i) + (j + 1);
      const data = seats.find(s => s.seat_label === label);
      return { label, status: data ? data.status : 'available' };
    })
  );

  return (
    <div className="page center-content">
      <h2>Select Seats: {event.name}</h2>
      {error && <div className="alert error">{error}</div>}
      
      <div className="legend"><span><div className="box green"></div> Available</span><span><div className="box yellow"></div> Selected</span><span><div className="box red"></div> Booked</span></div>
      <div className="screen-indicator">SCREEN</div>
      <div className="seat-grid">
        {grid.map((row, i) => (
          <div key={i} className="seat-row">
            {row.map(s => (
              <button key={s.label} className={`seat ${s.status === 'booked' ? 'booked' : selected.includes(s.label) ? 'selected' : 'available'}`} onClick={() => toggleSeat(s.label, s.status)}>{s.label}</button>
            ))}
          </div>
        ))}
      </div>
      <div className="booking-summary card">
        <p>Selected Seats: <strong>{selected.join(', ') || 'None'}</strong></p>
        <button onClick={handleBook} disabled={selected.length === 0} className="btn btn-primary btn-large" style={{width: '100%'}}>Confirm Booking (${selected.length * 10})</button>
      </div>
    </div>
  );
}