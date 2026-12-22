package game

// The system messages. House rules: warm, short, concrete; every number is
// real; no guilt, no threats, no shouting. {name} is ", Asha" or empty.
//
//	{unit} {part} {time} {worth}   the next part (time: " It takes about 4 minutes." or empty)
//	{streak} {away} {reviews}      "3 days", "1 day", "4 questions"
//	{today} {goal} {left}          XP numbers
//	{weak} {score}                 only in sitWeak

type situation int

const (
	sitFirstDay situation = iota
	sitBack
	sitRest
	sitGoalMet
	sitPathDone
	sitReviews
	sitWeak
	sitUnitNearly
	sitNearGoal
	sitStreak
	sitNext
)

var texts = map[situation][]string{
	sitFirstDay: {
		"Welcome{name}. You need no knowledge to begin. Your first step is \"{part}\".{time}",
		"Hello{name}. Everything here starts from zero. Open \"{part}\" and read one card at a time.{time}",
	},
	sitBack: {
		"Good to see you again{name}. Your place is saved: next is \"{part}\" in {unit}.",
		"Welcome back{name}. One small part is enough for today: \"{part}\".{time}",
		"Hello again{name}. Nothing is lost, all your finished parts are still here. Next: \"{part}\".",
	},
	sitRest: {
		"Yesterday was your rest day, so your streak of {streak} is safe. Next: \"{part}\".",
		"Rest days are part of learning. Your streak still stands at {streak}. Ready for \"{part}\"?",
	},
	sitGoalMet: {
		"You reached today's goal of {goal} XP. You can stop here with a good feeling.",
		"{today} XP today, and your goal was {goal}. Well done{name}.",
		"Today's goal is done. Sleep helps your brain keep what you learned.",
	},
	sitPathDone: {
		"You finished every unit on your path{name}. Open any unit to practise its lab and interview questions, or pick another path in settings.",
		"The whole path is done{name}. Keep it fresh: open any unit and go through its interview questions.",
	},
	sitReviews: {
		"{reviews} from earlier can be reviewed today. A short review now makes them stick.",
		"Your review list has {reviews} for today. You have seen all of this before.",
		"A good warm-up{name}: review {reviews} first, then learn something new.",
	},
	sitWeak: {
		"\"{weak}\" was tricky last time ({score}%). Read it once more, then try the quiz again.",
		"A second look at \"{weak}\" will help. You need 70% to pass and you had {score}%.",
		"Hard topics need two visits, that is normal. Open \"{weak}\" again when you are ready.",
	},
	sitUnitNearly: {
		"One part left in {unit}: \"{part}\".{time}",
		"You are almost through {unit}. Only \"{part}\" is missing.",
	},
	sitNearGoal: {
		"{left} XP left to today's goal. \"{part}\" gives you {worth}.",
		"You have {today} of {goal} XP today. One more part gets you there: \"{part}\".",
	},
	sitStreak: {
		"Your streak is at {streak}{name}. Next: \"{part}\".{time}",
		"A streak of {streak}: small steps add up. Today: \"{part}\".",
		"You keep coming back, {streak} so far in this streak. \"{part}\" is a good next step.",
	},
	sitNext: {
		"Next up{name}: \"{part}\" in {unit}.{time}",
		"Ready for one small step? \"{part}\" is waiting in {unit}.{time}",
	},
}
