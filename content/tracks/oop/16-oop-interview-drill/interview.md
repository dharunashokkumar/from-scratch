# Interview: Mock interview

### Q: Explain all four pillars with one single example. You have one minute.
**Mode:** no-ai

I take the payroll of a company. Employee keeps the salary private and changes it only through a checked function: encapsulation. The accounting code calls `pay()` and does not know how the amount is made: abstraction. Manager and Worker take over name and id from Employee: inheritance. One loop calls `pay()` on a list of `Employee*`, and each object uses its own version: polymorphism.

**Follow-ups:**
- Which of them would you miss most? (There is no right answer. Give a reason, for example: without encapsulation, every bug hunt covers the whole program.)

### Q: Design a parking lot. Talk me through your classes.
**Mode:** no-ai

First I ask: which vehicles, how is the price made, one floor or more, can a vehicle come twice? Then: Vehicle is abstract, with a plate, the arrival time and a virtual `fee(hours)`. Bike and Car override it. ParkingLot owns a list of slots, and each slot holds a vehicle or nothing. It offers `enter`, `leave` and `freeSlots`. The rules sit in ParkingLot: no plate twice, smallest free slot first, fee when leaving. Reading input stays outside.

**Follow-ups:**
- How do you add trucks that need two slots? (Vehicle gets a virtual `slotsNeeded()`, and `enter` looks for free neighbours.)
- How do you add a night price? (A pricing strategy that the lot receives from outside.)
- `enter` is slow with 10,000 slots. What do you do? (Keep the free numbers in a min-heap or a `set`, and a map from plate to slot.)

### Q: Design a library where members borrow books. Which class do people forget?
**Mode:** no-ai

Loan. A loan connects one member, one copy of a book and a due date. Without it, the date ends up in Book, and that fails as soon as there are two copies. I would separate Book, with title and author, from Copy, the real thing on the shelf. Library owns the copies and checks the limit per member. A fine rule can be an interface, because such rules change often.

**Follow-ups:**
- Where does the limit of books live? (In Library or in the member type. In one place only.)

### Q: You do not know the answer to a question. What do you do?
**Mode:** no-ai

I say it openly, and then I say what I know near it. For example: "I have not used weak_ptr yet. I know that shared_ptr counts owners, so I guess it is a pointer that does not count." Then I ask if this goes in the right direction. An honest guess with a reason shows how I think. A made-up answer falls apart at the next question.

**Follow-ups:**
- What do you do after the interview? (Write down the question the same day and look it up.)

### Q: Use an AI assistant to write the ParkingLot class. How do you make sure the result is right?
**Mode:** ai-pair

I give it the rules in clear sentences, and I write the test cases myself before I read its code: a full lot, the same plate twice, leaving twice, exactly 60 and 61 minutes, a lot with 0 slots. Then I read the code for ownership (who deletes the vehicles?), for the virtual destructor and for checks that come after a change. I run it with the address sanitizer. I accept a line only if I can explain it.

**Follow-ups:**
- Which mistake is typical here? (Rounding: `minutes / 60` in place of started hours, so that 61 minutes cost one hour.)
- What do you say if the interviewer forbids AI? (Fine. That is why the drill is done on paper.)
