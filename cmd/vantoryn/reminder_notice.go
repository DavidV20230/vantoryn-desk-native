package main

import "time"

const alarmRepeat = 8 * time.Second
const alarmSoundLimit = 2 * time.Minute
const alarmSnooze = 5 * time.Minute
const focusNoticeDuration = 25 * time.Second

type reminderNotice struct {
	kind  timedReminderKind
	at    time.Time
	task  string
	count int
}

type reminderQueue struct {
	active, next, snoozed      reminderNotice
	snoozeAt, opened, nextTone time.Time
}

func (q *reminderQueue) setActive(n reminderNotice, now time.Time) {
	q.active, q.opened, q.nextTone = n, now, now
}

func (q *reminderQueue) offer(n reminderNotice, now time.Time) bool {
	if q.active.at.IsZero() || n.kind == timedAlarm {
		if n.kind == timedAlarm && !q.active.at.IsZero() {
			if q.active.kind == timedAlarm {
				n.count += q.active.count
			} else if now.Sub(q.active.at) < focusNoticeDuration {
				q.next = q.active
			}
		}
		q.setActive(n, now)
		return true
	}
	q.next = n // Only retain the most recent focus transition.
	return false
}

func (q *reminderQueue) dismiss(now time.Time, snooze bool) {
	if snooze && !q.active.at.IsZero() && q.active.kind == timedAlarm {
		n := q.active
		if !q.snoozeAt.IsZero() {
			n.count += q.snoozed.count
		}
		q.snoozed, q.snoozeAt = n, now.Add(alarmSnooze)
	}
	q.active, q.opened, q.nextTone = reminderNotice{}, time.Time{}, time.Time{}
}

func (q *reminderQueue) toneDue(now time.Time) bool {
	return !q.active.at.IsZero() && !q.nextTone.IsZero() &&
		!now.Before(q.nextTone) && (q.active.kind != timedAlarm || now.Sub(q.opened) < alarmSoundLimit)
}

func (q *reminderQueue) focusExpired(now time.Time) bool {
	return !q.active.at.IsZero() && q.active.kind != timedAlarm && now.Sub(q.opened) >= focusNoticeDuration
}

func (q *reminderQueue) snoozeDue(now time.Time) (reminderNotice, bool) {
	if q.snoozeAt.IsZero() || now.Before(q.snoozeAt) {
		return reminderNotice{}, false
	}
	n := q.snoozed
	n.at = now
	q.snoozeAt, q.snoozed = time.Time{}, reminderNotice{}
	return n, true
}
