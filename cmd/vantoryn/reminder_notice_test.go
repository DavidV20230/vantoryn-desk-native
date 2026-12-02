package main

import (
	"testing"
	"time"
)

func TestReminderQueueCadencePriorityAndSnooze(t *testing.T) {
	now := time.Now()
	var q reminderQueue
	work := reminderNotice{kind: timedFocus, at: now, task: "原稿"}
	if !q.offer(work, now) || !q.toneDue(now) {
		t.Fatal("initial focus notice")
	}
	if !q.offer(reminderNotice{kind: timedAlarm, at: now, count: 2}, now) || q.next.task != "原稿" {
		t.Fatal("alarm priority or queued focus lost")
	}
	q.nextTone = now.Add(alarmRepeat)
	if q.toneDue(now.Add(alarmRepeat-time.Millisecond)) || !q.toneDue(now.Add(alarmRepeat)) || q.toneDue(now.Add(alarmSoundLimit)) {
		t.Fatal("alarm cadence escaped delay/cap")
	}
	q.dismiss(now.Add(2*time.Second), true)
	if q.toneDue(now.Add(alarmRepeat)) {
		t.Fatal("dismissed reminder can ring")
	}
	if _, ok := q.snoozeDue(now.Add(alarmSnooze)); ok {
		t.Fatal("snoozed too early")
	}
	if n, ok := q.snoozeDue(now.Add(alarmSnooze + 2*time.Second)); !ok || n.count != 2 || n.kind != timedAlarm {
		t.Fatalf("bad snooze: %+v", n)
	}
	if _, ok := q.snoozeDue(now.Add(2 * alarmSnooze)); ok {
		t.Fatal("snooze replayed twice")
	}
	q.offer(work, now)
	if q.focusExpired(now.Add(focusNoticeDuration-time.Second)) || !q.focusExpired(now.Add(focusNoticeDuration)) {
		t.Fatal("focus notice lifetime")
	}
}
