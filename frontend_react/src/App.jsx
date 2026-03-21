import React, { createContext, useState, useEffect } from 'react';
import { BrowserRouter, Routes, Route, Link } from 'react-router-dom';
import Home from './pages/Home';
import CreateEvent from './pages/CreateEvent';
import MyBookings from './pages/MyBookings';
import EventBooking from './pages/EventBooking';

export const UserContext = createContext();

export default function App() {
  const [user, setUser] = useState(localStorage.getItem('currentUser') || 'user-1');

  useEffect(() => {
    localStorage.setItem('currentUser', user);
    // Synchronize user state across multiple browser tabs!
    const handleStorage = (e) => {
      if (e.key === 'currentUser') setUser(e.newValue);
    };
    window.addEventListener('storage', handleStorage);
    return () => window.removeEventListener('storage', handleStorage);
  }, [user]);

  return (
    <UserContext.Provider value={{ user, setUser }}>
      <BrowserRouter>
        <nav className="navbar">
          <div className="nav-links">
            <Link to="/" className="nav-brand">🎟️ BookMyShow Clone</Link>
            <Link to="/">Events</Link>
            <Link to="/create">Create Event</Link>
            <Link to="/my-bookings">My Bookings</Link>
          </div>
          <div className="user-switcher">
            <label>Acting As: </label>
            <select value={user} onChange={(e) => setUser(e.target.value)}>
              {['user-1', 'user-2', 'user-3', 'user-4'].map(u => <option key={u} value={u}>{u.toUpperCase()}</option>)}
            </select>
          </div>
        </nav>
        <Routes>
          <Route path="/" element={<Home />} />
          <Route path="/create" element={<CreateEvent />} />
          <Route path="/my-bookings" element={<MyBookings />} />
          <Route path="/event/:id" element={<EventBooking />} />
        </Routes>
      </BrowserRouter>
    </UserContext.Provider>
  );
}