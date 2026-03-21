const createEventBtn = document.getElementById('create-event-btn');
const createForm = document.getElementById('create-form');
const eventNameInput = document.getElementById('event-name-input');
const submitEventBtn = document.getElementById('submit-event-btn');
const eventList = document.getElementById('event-list');

const API_BASE = '/api/v1'; // Relative path - works in Docker and development

let events = []; // Will be fetched from API
let currentSeatSelector = null;
let currentUser = 'user-1'; // Default user

// Inject custom styles for correct seat colors
const style = document.createElement('style');
style.innerHTML = `
    .seat { background-color: #28a745 !important; color: white; } /* Green for available */
    .seat.selected { background-color: #ffc107 !important; color: black; } /* Yellow for selected */
    .seat.occupied { background-color: #dc3545 !important; color: white; pointer-events: none; } /* Red for booked */
`;
document.head.appendChild(style);

// Inject User Switcher UI dynamically at the top
const topBar = document.createElement('div');
topBar.innerHTML = `
    <div style="margin-bottom: 20px; padding: 10px; background: #e9ecef; border-radius: 5px; display: inline-block;">
        <label for="user-select"><strong>Demonstration User: </strong></label>
        <select id="user-select" style="padding: 5px; border-radius: 3px; border: 1px solid #ccc; font-size: 16px;">
            <option value="user-1">User 1</option>
            <option value="user-2">User 2</option>
            <option value="user-3">User 3</option>
            <option value="user-4">User 4</option>
        </select>
        <small style="margin-left: 10px; color: #666;">(Open two tabs with different users to test concurrency!)</small>
    </div>
`;
document.body.insertBefore(topBar, document.body.firstChild);

// Inject "My Bookings" UI dynamically at the top
const myBookingsContainer = document.createElement('div');
myBookingsContainer.innerHTML = `
    <button id="my-bookings-btn" style="margin-bottom: 20px; padding: 10px; background: #007bff; color: white; border: none; border-radius: 4px; cursor: pointer;">View My Bookings</button>
    <div id="bookings-list-panel" style="display: none; background: #f9f9f9; padding: 20px; margin-bottom: 20px; border-radius: 5px; border: 1px solid #ddd; position: relative; box-shadow: 0 2px 10px rgba(0,0,0,0.05);">
        <button id="close-bookings-btn" style="position: absolute; top: 10px; right: 15px; background: transparent; border: none; font-size: 24px; cursor: pointer; color: #666;">&times;</button>
        <div id="bookings-content"></div>
    </div>
`;
createEventBtn.parentNode.insertBefore(myBookingsContainer, createEventBtn);

// Close the My Bookings panel
document.getElementById('close-bookings-btn').addEventListener('click', () => {
    document.getElementById('bookings-list-panel').style.display = 'none';
});

// Handle user change
document.getElementById('user-select').addEventListener('change', async (e) => {
    currentUser = e.target.value;
    const panel = document.getElementById('bookings-list-panel');
    if (panel.style.display === 'block') {
        await loadMyBookings(); // Refresh bookings if panel is open
    }
});

document.getElementById('my-bookings-btn').addEventListener('click', async () => {
    const panel = document.getElementById('bookings-list-panel');
    if (panel.style.display === 'block') {
        panel.style.display = 'none';
    } else {
        panel.style.display = 'block';
        await loadMyBookings();
    }
});

async function loadMyBookings() {
    const panel = document.getElementById('bookings-content');
    panel.innerHTML = 'Loading bookings...';
    try {
        const response = await fetch(`${API_BASE}/bookings?user_id=${currentUser}`);
        if (!response.ok) throw new Error('Failed to fetch bookings');
        const allBookings = await response.json();
        
        // Filter to show only the current user's ACTIVE bookings
        const userBookings = (allBookings || []).filter(b => b.user_id === currentUser && b.status === 'confirmed');
        
        if (userBookings.length === 0) {
            panel.innerHTML = '<p>You have no active bookings.</p>';
            return;
        }
        
        panel.innerHTML = '<h3 style="margin-top: 0;">My Bookings</h3>';
        userBookings.forEach(b => {
            const bDiv = document.createElement('div');
            bDiv.style.cssText = 'border-bottom: 1px solid #ccc; padding: 10px 0;';
            
            // Find event details from the globally loaded events array
            const eventInfo = events.find(e => e.id === b.event_id);
            const eventName = eventInfo ? eventInfo.name : 'Unknown Event';
            const eventDate = eventInfo ? new Date(eventInfo.event_date).toLocaleString() : 'Unknown Timing';
            
            bDiv.innerHTML = `
                <strong>Event:</strong> ${eventName} <br/>
                <strong>Timing:</strong> ${eventDate} <br/>
                <strong>Booking ID:</strong> <span style="font-size: 0.85em; color: #555;">${b.id}</span> <br/> 
                <strong>Seats Selected:</strong> ${b.seats ? b.seats.join(', ') : 'None'} | 
                <strong>Status:</strong> <span style="color: ${b.status === 'confirmed' ? 'green' : 'red'}; font-weight: bold;">${b.status.toUpperCase()}</span>
            `;

            if (b.status === 'confirmed') {
                const cancelBtn = document.createElement('button');
                cancelBtn.textContent = 'Cancel Booking';
                cancelBtn.style.cssText = 'margin-left: 15px; background: #dc3545; color: white; padding: 5px 10px; border: none; border-radius: 3px; cursor: pointer;';
                cancelBtn.addEventListener('click', async () => {
                    try {
                        cancelBtn.textContent = 'Cancelling...';
                        cancelBtn.disabled = true;
                        const res = await fetch(`${API_BASE}/bookings/${b.id}/cancel`, { method: 'POST' });
                        if (!res.ok) throw new Error('Failed to cancel booking');
                        await loadMyBookings(); // Refresh list
                        renderEventList(); // Refresh capacities on the main UI
                    } catch (err) {
                        alert(err.message);
                        cancelBtn.textContent = 'Cancel Booking';
                        cancelBtn.disabled = false;
                    }
                });
                bDiv.appendChild(cancelBtn);
            }
            panel.appendChild(bDiv);
        });
    } catch (err) {
        panel.innerHTML = `<p style="color: red;">Error: ${err.message}</p>`;
    }
}

async function renderEventList() {
    try {
        const response = await fetch(`${API_BASE}/events`);
        if (!response.ok) throw new Error('Failed to fetch events');
        events = await response.json();
        eventList.innerHTML = '';
        events.forEach((event) => {
            const eventItem = document.createElement('div');
            eventItem.classList.add('event-item');
            eventItem.innerHTML = `<span class="event-name">${event.name} <small style="color: #666;">(${event.total_capacity - event.booked_count} / ${event.total_capacity} seats available)</small></span> <button class="delete-btn">Delete</button>`;
            eventItem.dataset.eventId = event.id;
            eventItem.addEventListener('click', (e) => {
                if (!e.target.classList.contains('delete-btn')) {
                    toggleSeatSelector(event, eventItem);
                }
            });
            const deleteBtn = eventItem.querySelector('.delete-btn');
            deleteBtn.addEventListener('click', async () => {
                try {
                    const deleteResponse = await fetch(`${API_BASE}/events/${event.id}`, { method: 'DELETE' });
                    if (!deleteResponse.ok) throw new Error('Failed to delete event');
                    renderEventList();
                    // Remove seat selector if it was for this event
                    if (currentSeatSelector && currentSeatSelector.previousElementSibling === eventItem) {
                        currentSeatSelector.remove();
                        currentSeatSelector = null;
                    }
                } catch (error) {
                    console.error('Delete error:', error);
                    alert('Failed to delete event');
                }
            });
            eventList.appendChild(eventItem);
        });
    } catch (error) {
        console.error('Fetch events error:', error);
        eventList.innerHTML = '<p>Failed to load events</p>';
    }
}

async function toggleSeatSelector(event, eventItem) {
    // Remove any existing seat selector
    if (currentSeatSelector) {
        const isSameEvent = currentSeatSelector.previousElementSibling === eventItem;
        currentSeatSelector.remove();
        currentSeatSelector = null;
        if (isSameEvent) return; // Toggle off if clicking the same event
    }

    try {
        // Fetch event details
        const eventResponse = await fetch(`${API_BASE}/events/${event.id}`);
        if (!eventResponse.ok) throw new Error('Failed to fetch event details');
        const eventDetails = await eventResponse.json();

        // Fetch seats
        const seatsResponse = await fetch(`${API_BASE}/events/${event.id}/seats`);
        if (!seatsResponse.ok) throw new Error('Failed to fetch seats');
        const seatsData = await seatsResponse.json();

        // Create occupied seats array
        const occupiedSeats = seatsData.filter(seat => seat.status === 'booked').map(seat => seat.seat_label);

        const seatSelector = document.createElement('div');
        seatSelector.classList.add('seat-selector');
        seatSelector.innerHTML = `
            <div style="display: flex; justify-content: space-between; align-items: center;">
                <h2 style="margin: 0;">Select Seats for ${event.name}</h2>
                <button class="close-selector-btn" style="background: transparent; border: none; font-size: 24px; cursor: pointer; color: #666;">&times;</button>
            </div>
            <div class="legend">
                <div class="legend-item">
                    <div class="seat-sample" style="background-color: #28a745;"></div>
                    <span>🟢 Available</span>
                </div>
                <div class="legend-item">
                    <div class="seat-sample" style="background-color: #ffc107;"></div>
                    <span>🟡 Selected</span>
                </div>
                <div class="legend-item">
                    <div class="seat-sample" style="background-color: #dc3545;"></div>
                    <span>🔴 Booked</span>
                </div>
            </div>
            <div class="screen">Screen</div>
            <div class="seats"></div>
            <div class="info">
                <p>Selected Seats: <span class="selected-seats">None</span></p>
                <p>Total Price: $<span class="total-price">0</span></p>
            </div>
            <button class="book-btn">Book Now</button>
            <div class="message"></div>
        `;

        eventItem.insertAdjacentElement('afterend', seatSelector);
        currentSeatSelector = seatSelector;
        
        seatSelector.querySelector('.close-selector-btn').addEventListener('click', () => {
            seatSelector.remove();
            currentSeatSelector = null;
        });

        const seatsContainer = seatSelector.querySelector('.seats');
        const selectedSeatsDisplay = seatSelector.querySelector('.selected-seats');
        const totalPriceDisplay = seatSelector.querySelector('.total-price');
        const bookBtn = seatSelector.querySelector('.book-btn');
        const messageDiv = seatSelector.querySelector('.message');

        let selectedSeats = [];
        const seatPrice = 10; // Assuming fixed price

        function createSeats() {
            seatsContainer.innerHTML = '';
            for (let i = 0; i < eventDetails.rows; i++) {
                for (let j = 0; j < eventDetails.seats_per_row; j++) {
                    const seatLabel = String.fromCharCode(65 + i) + (j + 1);
                    const seat = document.createElement('div');
                    seat.classList.add('seat');
                    seat.textContent = seatLabel;
                    
                    if (occupiedSeats.includes(seatLabel)) {
                        seat.classList.add('occupied');
                    } else {
                        seat.addEventListener('click', toggleSeat);
                    }
                    
                    seatsContainer.appendChild(seat);
                }
            }
        }

        function toggleSeat(e) {
            const seat = e.target;
            const seatLabel = seat.textContent;
            if (seat.classList.contains('selected')) {
                seat.classList.remove('selected');
                selectedSeats = selectedSeats.filter(s => s !== seatLabel);
            } else {
                seat.classList.add('selected');
                selectedSeats.push(seatLabel);
            }
            updateDisplay();
        }

        function updateDisplay() {
            selectedSeatsDisplay.textContent = selectedSeats.join(', ') || 'None';
            totalPriceDisplay.textContent = selectedSeats.length * seatPrice;
        }

        bookBtn.addEventListener('click', async () => {
            if (selectedSeats.length > 0) {
                try {
                    const bookResponse = await fetch(`${API_BASE}/events/${event.id}/book`, {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({ user_id: currentUser, seats: selectedSeats })
                    });
                    if (!bookResponse.ok) {
                        const error = await bookResponse.json();
                        // Extract the detailed error string showing exactly which seats failed
                        throw new Error(error.error || error.message || 'Booking failed');
                    }
                    const booking = await bookResponse.json();
                    messageDiv.textContent = `Booking confirmed! Booking ID: ${booking.id}`;
                    messageDiv.style.color = 'green';
                    selectedSeats = [];
                    updateDisplay();
                    // Refresh seats
                    const updatedSeatsResponse = await fetch(`${API_BASE}/events/${event.id}/seats`);
                    const updatedSeatsData = await updatedSeatsResponse.json();
                    const updatedOccupiedSeats = updatedSeatsData.filter(seat => seat.status === 'booked').map(seat => seat.seat_label);
                    occupiedSeats.splice(0, occupiedSeats.length, ...updatedOccupiedSeats);
                    createSeats();
                    // Refresh event list to update the capacity numbers
                    renderEventList();
                } catch (error) {
                    console.error('Booking error:', error);
                    messageDiv.textContent = `Booking failed: ${error.message}`;
                    messageDiv.style.color = 'red';
                }
            } else {
                messageDiv.textContent = 'Please select at least one seat.';
                messageDiv.style.color = 'red';
                setTimeout(() => {
                    messageDiv.textContent = '';
                }, 3000);
            }
        });

        createSeats();
    } catch (error) {
        console.error('Toggle seat selector error:', error);
        alert('Failed to load seat selector');
    }
}

// Inject Close Button into Create Event Form
const closeCreateBtn = document.createElement('button');
closeCreateBtn.innerHTML = '&times;';
closeCreateBtn.style.cssText = 'float: right; background: transparent; border: none; font-size: 24px; cursor: pointer; color: #666; margin-top: -5px;';
closeCreateBtn.type = 'button';
closeCreateBtn.addEventListener('click', () => {
    createForm.style.display = 'none';
});
createForm.insertBefore(closeCreateBtn, createForm.firstChild);

createEventBtn.addEventListener('click', () => {
    createForm.style.display = 'block';
});

submitEventBtn.addEventListener('click', async () => {
    const eventName = eventNameInput.value.trim();
    if (eventName) {
        try {
            const createResponse = await fetch(`${API_BASE}/events`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    name: eventName,
                    description: '',
                    venue: 'Main Hall',
                    event_date: new Date(Date.now() + 30 * 24 * 60 * 60 * 1000).toISOString(), // 30 days from now
                    rows: 6,
                    seats_per_row: 10
                })
            });
            if (!createResponse.ok) throw new Error('Failed to create event');
            const newEvent = await createResponse.json();
            eventNameInput.value = '';
            createForm.style.display = 'none';
            renderEventList();
        } catch (error) {
            console.error('Create event error:', error);
            alert('Failed to create event');
        }
    }
});

// Initialize
renderEventList();