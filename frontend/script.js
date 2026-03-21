const createEventBtn = document.getElementById('create-event-btn');
const createForm = document.getElementById('create-form');
const eventNameInput = document.getElementById('event-name-input');
const submitEventBtn = document.getElementById('submit-event-btn');
const eventList = document.getElementById('event-list');

const rows = 6;
const seatsPerRow = 10;
const seatPrice = 10;

let events = []; // Array to store events
let currentSeatSelector = null;

function renderEventList() {
    eventList.innerHTML = '';
    events.forEach((event, index) => {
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
        deleteBtn.addEventListener('click', () => {
            events = events.filter(e => e.id !== event.id);
            renderEventList();
            // Remove seat selector if it was for this event
            if (currentSeatSelector && currentSeatSelector.previousElementSibling === eventItem) {
                currentSeatSelector.remove();
                currentSeatSelector = null;
            }
        });
        eventList.appendChild(eventItem);
    });
}

function toggleSeatSelector(event, eventItem) {
    // Remove any existing seat selector
    if (currentSeatSelector) {
        currentSeatSelector.remove();
        currentSeatSelector = null;
    }

    // Create new seat selector below the clicked event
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
    let occupiedSeats = [5, 15, 25, 35, 45]; // Example occupied seats

    function createSeats() {
        seatsContainer.innerHTML = '';
        for (let i = 0; i < rows; i++) {
            for (let j = 0; j < seatsPerRow; j++) {
                const seat = document.createElement('div');
                seat.classList.add('seat');
                seat.dataset.row = i;
                seat.dataset.seat = j;
                seat.textContent = `${String.fromCharCode(65 + i)}${j + 1}`;
                
                if (occupiedSeats.includes(i * seatsPerRow + j)) {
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
        if (seat.classList.contains('selected')) {
            seat.classList.remove('selected');
            selectedSeats = selectedSeats.filter(s => s !== seat.textContent);
        } else {
            seat.classList.add('selected');
            selectedSeats.push(seat.textContent);
        }
        updateDisplay();
    }

    function updateDisplay() {
        selectedSeatsDisplay.textContent = selectedSeats.join(', ') || 'None';
        totalPriceDisplay.textContent = selectedSeats.length * seatPrice;
    }

    bookBtn.addEventListener('click', () => {
        if (selectedSeats.length > 0) {
            messageDiv.textContent = `Booking confirmed for ${event.name}! Seats: ${selectedSeats.join(', ')} | Total: $${selectedSeats.length * seatPrice}`;
            messageDiv.style.color = 'green';
            selectedSeats = [];
            updateDisplay();
            createSeats(); // Reset seats
        } else {
            messageDiv.textContent = 'Please select at least one seat.';
            messageDiv.style.color = 'red';
            setTimeout(() => {
                messageDiv.textContent = '';
            }, 3000);
        }
    });

    createSeats();
}

createEventBtn.addEventListener('click', () => {
    createForm.style.display = createForm.style.display === 'none' ? 'block' : 'none';
});

submitEventBtn.addEventListener('click', () => {
    const eventName = eventNameInput.value.trim();
    if (eventName) {
        events.push({ name: eventName, id: Date.now() });
        eventNameInput.value = '';
        createForm.style.display = 'none';
        renderEventList();
    }
});

// Initialize
renderEventList();