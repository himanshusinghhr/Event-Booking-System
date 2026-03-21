const createEventBtn = document.getElementById('create-event-btn');
const createForm = document.getElementById('create-form');
const eventNameInput = document.getElementById('event-name-input');
const submitEventBtn = document.getElementById('submit-event-btn');
const eventList = document.getElementById('event-list');

const API_BASE = 'http://localhost:8080/api/v1'; // Change to 'http://api:8080/api/v1' when running in Docker

let events = []; // Will be fetched from API
let currentSeatSelector = null;

async function renderEventList() {
    try {
        const response = await fetch(`${API_BASE}/events`);
        if (!response.ok) throw new Error('Failed to fetch events');
        events = await response.json();
        eventList.innerHTML = '';
        events.forEach((event) => {
            const eventItem = document.createElement('div');
            eventItem.classList.add('event-item');
            eventItem.innerHTML = `<span class="event-name">${event.name}</span> <button class="delete-btn">Delete</button>`;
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
        currentSeatSelector.remove();
        currentSeatSelector = null;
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
            <h2>Select Seats for ${event.name}</h2>
            <div class="legend">
                <div class="legend-item">
                    <div class="seat-sample" style="background-color: #ddd;"></div>
                    <span>🟢 Available</span>
                </div>
                <div class="legend-item">
                    <div class="seat-sample selected"></div>
                    <span>🟡 Selected</span>
                </div>
                <div class="legend-item">
                    <div class="seat-sample occupied"></div>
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
                        body: JSON.stringify({ user_id: 'user-1', seats: selectedSeats })
                    });
                    if (!bookResponse.ok) {
                        const error = await bookResponse.json();
                        throw new Error(error.message || 'Booking failed');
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

createEventBtn.addEventListener('click', () => {
    createForm.style.display = createForm.style.display === 'none' ? 'block' : 'none';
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