import { useState, useEffect } from "react";
import * as api from "./api";
import type { Habit } from "./api";

const DEFAULT_DAYS = 30;

function parseISODate(dateStr: string) {
  return dateStr.split("T")[0];
}

function getTodayDate() {
  return new Date().toISOString().split("T")[0];
}

export default function App() {
  const [habits, setHabits] = useState<Habit[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [newHabitName, setNewHabitName] = useState("");
  const [editingId, setEditingId] = useState<string | null>(null);
  const [editingName, setEditingName] = useState("");

  // Load habits from API on mount
  useEffect(() => {
    loadHabits();
  }, []);

  const loadHabits = async () => {
    try {
      setLoading(true);
      const data = await api.fetchHabits();
      setHabits(data);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to load habits");
    } finally {
      setLoading(false);
    }
  };

  const toggleHabitToday = async (habitId: string) => {
    const today = getTodayDate();

    try {
      const updatedHabit = await api.toggleHabitDate(habitId, today);
      setHabits((prevHabits) =>
        prevHabits.map((habit) =>
          habit.id === habitId ? updatedHabit : habit
        )
      );
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to toggle habit");
    }
  };

  const addHabit = async (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Enter" && newHabitName.trim()) {
      try {
        const newHabit = await api.createHabit(newHabitName.trim());
        setHabits([...habits, newHabit]);
        setNewHabitName("");
        setError(null);
      } catch (err) {
        setError(err instanceof Error ? err.message : "Failed to create habit");
      }
    }
  };

  const deleteHabit = async (habitId: string) => {
    const habit = habits.find(h => h.id === habitId);
    const habitName = habit ? habit.name : "this habit";
    
    if (!confirm(`Are you sure you want to delete "${habitName}"?`)) {
      return;
    }

    try {
      await api.deleteHabit(habitId);
      setHabits(habits.filter((habit) => habit.id !== habitId));
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to delete habit");
    }
  };

  const startEditing = (habitId: string, currentName: string) => {
    setEditingId(habitId);
    setEditingName(currentName);
  };

  const saveEdit = async () => {
    if (editingName.trim() && editingId) {
      try {
        const updatedHabit = await api.updateHabit(editingId, editingName.trim());
        setHabits(
          habits.map((habit) =>
            habit.id === editingId ? updatedHabit : habit
          )
        );
        setEditingId(null);
        setEditingName("");
        setError(null);
      } catch (err) {
        setError(err instanceof Error ? err.message : "Failed to update habit");
      }
    }
  };

  const cancelEdit = () => {
    setEditingId(null);
    setEditingName("");
  };

  const handleEditKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Enter") {
      saveEdit();
    } else if (e.key === "Escape") {
      cancelEdit();
    }
  };

  const calculateAll = () => {
    if (habits.length === 0) return 0;

    const today = getTodayDate();
    let totalDays = habits.length * DEFAULT_DAYS;
    let totalDone = 0;

    habits.forEach((habit) => {
      totalDone += habit.done.filter((date) => date <= today).length;
    });

    return totalDays > 0 ? Math.round((totalDone / totalDays) * 100) : 0;
  };

  const calculateHabit = (habit: Habit) => {
    const today = getTodayDate();
    const totalDone = habit.done.filter((date) => date <= today).length;
    return Math.round((totalDone / DEFAULT_DAYS) * 100);
  };

  if (loading) {
    return (
      <main className="flex items-center justify-center min-h-screen">
        <p className="text-xl">Loading habits...</p>
      </main>
    );
  }

  if (error) {
    return (
      <main className="flex flex-col items-center justify-center min-h-screen gap-4">
        <p className="text-xl text-red-600">Error: {error}</p>
        <button
          onClick={loadHabits}
          className="px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700"
        >
          Retry
        </button>
      </main>
    );
  }

  return (
    <main className="grid grid-cols-2 gap-4 w-xl mx-auto my-16">
      <div className="flex items-center justify-center pt-6 pb-14">
        <h1 className="font-bold text-8xl">{calculateAll()}%</h1>
      </div>
      <div>
        <fieldset>
          <legend className="sr-only">Checkboxes</legend>

          <div className="flex flex-col items-start gap-2 max-h-50 overflow-y-auto pr-2">
            {habits.map((habit) => {
              const today = getTodayDate();
              const isDone = habit.done.includes(today);
              const isEditing = editingId === habit.id;

              return (
                <div key={habit.id} className="inline-flex items-center gap-2">
                  <input
                    type="checkbox"
                    className="size-5 rounded border-gray-300 shadow-sm"
                    id={habit.id}
                    checked={isDone}
                    onChange={() => toggleHabitToday(habit.id)}
                  />
                  {isEditing ? (
                    <input
                      type="text"
                      className="p-1 border rounded font-semibold text-gray-800"
                      value={editingName}
                      onChange={(e) => setEditingName(e.target.value)}
                      onKeyDown={handleEditKeyDown}
                      onBlur={saveEdit}
                      autoFocus
                    />
                  ) : (
                    <label
                      htmlFor={habit.id}
                      className="font-semibold text-gray-800"
                    >
                      {habit.name}
                    </label>
                  )}
                  |
                  <button
                    onClick={() => startEditing(habit.id, habit.name)}
                    className="underline text-xs cursor-pointer"
                  >
                    edit
                  </button>
                  <button
                    onClick={() => deleteHabit(habit.id)}
                    className="underline text-xs text-red-600 cursor-pointer"
                  >
                    del
                  </button>
                </div>
              );
            })}
            <input
              type="text"
              placeholder="Add new habit"
              className="mt-2 p-1 px-2 border rounded font-semibold"
              value={newHabitName}
              onChange={(e) => setNewHabitName(e.target.value)}
              onKeyDown={addHabit}
            />
          </div>
        </fieldset>
      </div>
      {habits.map((habit) => {
        return (
          <div key={habit.id} className="flex flex-col gap-2 p-2 rounded-md">
            <div className="flex justify-between text-lg font-semibold">
              <p>{habit.name}</p>
              <p>{calculateHabit(habit)}%</p>
            </div>
            <div className="flex gap-0.5">
              {Array.from({ length: DEFAULT_DAYS }).map((_, index) => {
                const startDate = new Date(habit.startDate);
                startDate.setDate(startDate.getDate() + index);

                const date = parseISODate(startDate.toISOString());
                const isDone = habit.done.includes(date);

                return (
                  <div
                    key={index}
                    className={`group w-full h-8 rounded relative ${isDone ? "bg-green-600 hover:bg-green-800/80" : date < getTodayDate() ? "bg-red-400" : "bg-gray-400"}`}
                  >
                    <div className="absolute hidden group-hover:flex bg-white rounded border border-gray-400 px-4 py-2 z-10 -bottom-12 w-28 text-sm justify-center items-center">
                      {date}
                    </div>
                  </div>
                );
              })}
            </div>
          </div>
        );
      })}
    </main>
  );
}
