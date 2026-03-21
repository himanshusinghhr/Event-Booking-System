import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { API_BASE } from '../api';

export default function CreateEvent() {
  const [name, setName] = useState('');
  const navigate = useNavigate();

  const handleSubmit = async (e) => {
    e.preventDefault();
    const res = await fetch(`${API_BASE}/events`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        name, description: 'Created from React frontend', venue: 'Main Hall',
        event_date: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(),
        rows: 6, seats_per_row: 10
      })
    });
    if (res.ok) navigate('/');
    else alert('Failed to create event');
  };

  return (
    <div className="page create-page">
      <h2>Create New Event</h2>
      <form onSubmit={handleSubmit} className="card">
        <div className="form-group">
          <label>Event Name</label>
          <input value={name} onChange={e => setName(e.target.value)} required placeholder="e.g. The Avengers Movie" />
        </div>
        <button type="submit" className="btn btn-primary">Publish Event</button>
      </form>
    </div>
  );
}