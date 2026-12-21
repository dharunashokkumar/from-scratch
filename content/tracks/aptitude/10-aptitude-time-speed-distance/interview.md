### Q: (Puzzle asked aloud) Two trains are 100 km apart on the same track, moving towards each other at 50 km/h each. A bird starts at one train and flies at 75 km/h to the other, turns back, and keeps doing this until the trains meet. How far does the bird fly?
**Mode:** no-ai

75 km. Do not trace the bird's zig-zags. The trains close the gap at
50 + 50 = 100 km/h, so they meet after 100 / 100 = 1 hour. The bird flies for that
whole hour at 75 km/h, so it covers 75 km.

What the interviewer is checking: whether you look for the simple quantity
(time) instead of summing an infinite series. Saying "the trip lasts one hour,
and the bird is flying all of it" is the whole answer.

**Follow-ups:**
- How far does the bird fly if the trains are at 40 and 60 km/h? (Still 1 hour, so still 75 km.)
- Where do the trains meet in that case? (40 km from the slower train's start.)

### Q: Estimate how long a 50 GB backup takes to copy over a 100 Mbps link.
**Mode:** no-ai

It is the same triangle: time = size / speed.
1. Units: 50 GB is 50 x 8 = 400 gigabits = 400,000 megabits.
2. 400,000 / 100 = 4,000 seconds, a little over 66 minutes.
3. Real links rarely run at full line rate (protocol overhead, disk speed, other
   traffic), so I would say "about 70-90 minutes" and measure the first few
   minutes to refine it.

The common slip is mixing bytes and bits (B versus b), which gives an answer 8
times too small.

**Follow-ups:**
- How long on a 1 Gbps link? (About 400 s at full rate, so 7-10 minutes in practice.)
- If you compress the data to 30% of its size first, what changes? (Time on the wire drops to about 30%, but compression itself takes CPU time.)

### Q: An AI tool answered "A 200 m train at 72 km/h crosses a 300 m platform in 15 seconds." Check it.
**Mode:** ai-pair

The AI's working:

```
Speed = 72 x 5/18 = 20 m/s
Time = platform / speed = 300 / 20 = 15 s
```

The unit change is right. The mistake is the distance: the train has crossed the
platform only when its tail leaves the far end, so it must cover its own length
plus the platform.

Correct working:
1. Distance = 200 + 300 = 500 m.
2. Time = 500 / 20 = 25 seconds.

A sanity check catches it: the train alone takes 200 / 20 = 10 s just to pass a
pole, so passing a 300 m platform must take longer than 15 s by more than a few
seconds; 10 s for its own length plus 15 s for the platform is 25 s.

**Follow-ups:**
- How long would it take to cross another 300 m train coming the other way at 36 km/h? (Relative 30 m/s, distance 500 m, so 16.67 s, written exactly as 50/3 s.)
- Given only that a train crosses a pole in 10 s and a 300 m platform in 25 s, find its length and speed. (20 m/s and 200 m.)

### Q: You leave home at 8 am for an office 30 km away at 20 km/h. A colleague leaves the same home area at 8:30 am at 40 km/h. Who reaches first, and when does the colleague pass you?
**Mode:** no-ai

1. You need 30 / 20 = 1.5 h, so you reach at 9:30 am.
2. The colleague needs 30 / 40 = 0.75 h, so reaches at 9:15 am, first.
3. Passing: at 8:30 you are 10 km ahead. The colleague closes the gap at
   40 - 20 = 20 km/h (same direction, so subtract). 10 / 20 = 0.5 h, so at 9:00 am,
   20 km from home.
4. Check: you, 1 h at 20 = 20 km; colleague, 0.5 h at 40 = 20 km. Same point.

**Follow-ups:**
- When would the colleague have to leave to reach at the same time as you? (9:30 minus 45 minutes = 8:45 am.)
- What if the colleague drove towards you from the office instead? (Then add the speeds for the meeting time.)
