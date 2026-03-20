export type Event = {
  id: string;
  name: string;
  capacity: number;
  bookedCount: number;
  remainingSpots: number;
};

export type Booking = {
  id: string;
  eventId: string;
  status: string;
  createdAt?: string;
};

