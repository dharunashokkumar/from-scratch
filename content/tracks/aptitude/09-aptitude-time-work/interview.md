### Q: One engineer would take 10 days to finish a migration and another would take 15 days. If they work on it together, when will it be done?
**Mode:** no-ai

In theory 6 days. Call the migration 30 units (LCM of 10 and 15). The first
engineer does 3 units a day, the second 2, together 5, so 30 / 5 = 6 days.
Rates add; days do not.

Then the real-world part: two people rarely hit the full combined rate. They need
to split the work, review each other's changes and avoid stepping on the same
files, so I would plan for 7-8 days and say why. If the work cannot be split
(one long data copy, for example), adding a person may not help at all.

**Follow-ups:**
- What if the second engineer joins only after 2 days? (2 x 3 = 6 units done, 24 left at 5 a day = 4.8 days, 6.8 days in all.)
- When can adding people make a project later? (When the new people need training and coordination, which costs the existing people time.)

### Q: (Puzzle asked aloud) If 5 machines make 5 widgets in 5 minutes, how long do 100 machines take to make 100 widgets?
**Mode:** no-ai

5 minutes. From the first sentence, one machine makes one widget in 5 minutes
(5 machines, 5 widgets, 5 minutes, so each machine makes 1). 100 machines working
side by side make 100 widgets in the same 5 minutes.

The tempting answer is 100 minutes, from copying the pattern of the numbers.
Interviewers use this to see whether you reason about the rate per machine before
you calculate.

**Follow-ups:**
- How many widgets do 10 machines make in 1 hour? (Each makes 12 an hour, so 120.)
- Write it with the man-days formula. (5 x 5 / 5 = 100 x T / 100, so T = 5.)

### Q: An AI was asked "A can finish a job in 10 days and B in 15 days. They start together, but B leaves 5 days before the job is finished. How long does the job take?" It answered 6 and 2/3 days. Find the problem.
**Mode:** ai-pair

The AI's working:

```
Total = 30 units. A = 3/day, B = 2/day.
Together for 5 days: 5 x 5 = 25 units.
Remaining 5 units by A: 5/3 days.
Total = 5 + 5/3 = 6 2/3 days.
```

The units and rates are right, but it read "B leaves 5 days **before the job is
finished**" as "B leaves **after** 5 days". Those are different stories.

Correct working:
1. Let the whole job take T days. A works all T days; B works T - 5 days.
2. 3T + 2(T - 5) = 30, so 5T = 40 and T = 8 days.
3. Check: A does 24 units, B works 3 days and does 6. Total 30.

In an AI-pair round I would say: "The arithmetic is right; the setup misread the
condition. I check this kind of answer by replaying the timeline: with T = 6 2/3,
B would have left at day 1 2/3, which does not match the question."

**Follow-ups:**
- What would "B leaves after 5 days" give? (The AI's 6 2/3 days, correct for that question.)
- How would you set this up if A also took a 2-day break in the middle? (A works T - 2 days: 3(T - 2) + 2(T - 5) = 30, T = 9.2.)

### Q: A task needs 4 engineers for 30 days. After 10 days the manager adds 2 more engineers. When will it finish, and what would you warn the manager about?
**Mode:** no-ai

1. Total effort = 4 x 30 = 120 engineer-days.
2. In the first 10 days, 4 x 10 = 40 are done; 80 are left.
3. With 6 engineers, 80 / 6 = 13 and 1/3 days more.
4. Finish at about day 23 and 1/3 instead of day 30.

The warning: this treats people as interchangeable units. New people need time
to learn the codebase, and the existing four lose time helping them, so the real
gain is smaller, and sometimes negative in the first weeks (Brooks's law).

**Follow-ups:**
- How many engineers would be needed from day 10 to finish by day 20? (80 / 10 = 8.)
- What kind of task does gain almost the full speed-up from more people? (Many independent pieces, like migrating 200 separate services.)
