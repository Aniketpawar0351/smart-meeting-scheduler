# Smart Meeting Scheduler – Scheduling Algorithm

This document explains the approach used in the **Smart Meeting Scheduler** to find the best meeting slot among a group of participants.

---

## 🧩 Step-by-Step Algorithm

### 1️⃣ Fetch Busy Slots
- For each participant in the request, query the database for all their events (`start_time`, `end_time`) within the requested `timeRange` (`start` → `end`).
- Collect all these events into a list of **busy slots**.

---

### 2️⃣ Merge Busy Slots
- Sort all busy slots by `start_time`.
- Merge overlapping intervals into a single combined busy timeline.
  - Example:  
    - Alice has `[09:00–10:00]`  
    - Bob has `[09:30–11:00]`  
    - → Merged interval = `[09:00–11:00]`.

This ensures we correctly represent when **all participants are busy**.

---

### 3️⃣ Find Free Slots
- Starting from `timeRange.start`, compute gaps between busy slots:
  - If `curr` < next busy start → free slot = `[curr, nextBusyStart]`.
  - After the last busy slot, if `curr` < `timeRange.end` → add `[curr, timeRange.end]`.
- Free slots are now the potential windows for scheduling.

Example:  
```
timeRange = [08:00–22:00]
Busy = [09:50–10:50], [12:10–13:00], [16:00–17:00]
Free = [08:00–09:50], [10:50–12:10], [13:00–16:00], [17:00–22:00]
```

---

### 4️⃣ Traverse Free Slots (1-minute increments)
- For each free slot:
  - Traverse minute-by-minute (instead of 30 min blocks).
  - At each minute `t`, check if `[t, t+durationMinutes]` fits entirely inside the free slot.
  - If yes, mark it as a **valid candidate slot**.

This ensures high precision scheduling, like Google Calendar or Outlook “Suggested Times”.

---

### 5️⃣ Filter Valid Slots
- Valid slot conditions:
  - Slot **fully inside** requested `timeRange`.
  - Slot length ≥ `durationMinutes`.

All valid slots are collected in an array.

---

### 6️⃣ Scoring System (Future Work)
Currently, the first valid slot is returned.  
In the future, scoring will be applied to rank slots based on heuristics.

---

## 🔮 Scoring Heuristics (Planned)

Each candidate slot will be scored with penalties (lower score = better):

1. **Earlier Slots Preferred**
   - `+10 penalty per hour later`.
   - Earlier in the day is better.

2. **Avoid Gaps**
   - If a slot leaves <30m gap before/after another meeting → `+20 penalty`.

3. **Buffer Time**
   - If slot is directly adjacent to another meeting → `+15 penalty`.
   - If ≥15m buffer → no penalty.

4. **Working Hours Preference (09:00–17:00)**
   - Inside → `+0`.
   - Outside → `+50 penalty`.

5. **Additional Considerations (future)**
   - Prefer slots overlapping with existing **team working hours**.
   - Consider **participant time zones**.
   - Balance between **earliest possible vs. fairness across participants**.

The **lowest total penalty** slot will be chosen.

---

## ✅ Example Workflow

Request:
```json
{
  "participantIds": [1,2],
  "durationMinutes": 60,
  "timeRange": {
    "start": "2025-08-23T08:00:00Z",
    "end": "2025-08-23T23:00:00Z"
  }
}
```

Steps:
1. Fetch events for Alice + Bob → Busy slots.  
2. Merge overlapping intervals.  
3. Compute free slots.  
4. Traverse free slots minute-by-minute.  
5. Collect valid slots ≥ 60m.  
6. Choose first valid slot (current implementation).  
7. In future → apply scoring system to pick **best** slot.

---

## 📌 Summary
- **Current State**: Finds all valid free slots and returns the first one.  
- **Future Plan**: Implement scoring system for optimal slot selection based on heuristics.  
