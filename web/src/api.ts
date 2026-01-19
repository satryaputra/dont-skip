export interface Habit {
  id: string;
  name: string;
  startDate: string;
  done: string[];
}

const API_BASE = '/api';

export async function fetchHabits(): Promise<Habit[]> {
  const response = await fetch(`${API_BASE}/habits`);
  if (!response.ok) {
    throw new Error('Failed to fetch habits');
  }
  return response.json();
}

export async function createHabit(name: string, startDate?: string): Promise<Habit> {
  const response = await fetch(`${API_BASE}/habits`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ name, startDate }),
  });
  if (!response.ok) {
    throw new Error('Failed to create habit');
  }
  return response.json();
}

export async function updateHabit(id: string, name: string): Promise<Habit> {
  const response = await fetch(`${API_BASE}/habits/${id}`, {
    method: 'PUT',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ name }),
  });
  if (!response.ok) {
    throw new Error('Failed to update habit');
  }
  return response.json();
}

export async function deleteHabit(id: string): Promise<void> {
  const response = await fetch(`${API_BASE}/habits/${id}`, {
    method: 'DELETE',
  });
  if (!response.ok) {
    throw new Error('Failed to delete habit');
  }
}

export async function toggleHabitDate(id: string, date: string): Promise<Habit> {
  const response = await fetch(`${API_BASE}/habits/${id}/toggle`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ date }),
  });
  if (!response.ok) {
    throw new Error('Failed to toggle habit date');
  }
  return response.json();
}
