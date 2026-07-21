# Coverage metrics
- Pre-run: 65.3%
- Post-run: 100.0% (0 uncovered statements)

# Seams added
None.

# Notes
- Added rosy_extra_test.go covering constructors (NewDateKey/Entry/CollectionRef,
  NewRosyUserEntry), getters (LastCycle, LastPeriodStarDate), Intensities.IsEmpty,
  intensity Value() methods, and CycleBrief.Validate branches.
- Extended TestRosyUserDbo_Validate with Days-loop branches (invalid day, day
  with note, days out of order, valid ordered days).
- Consolidated the two near-duplicate sub-tables in TestPeriodBrief_Validate into
  one table and added negative-periodDays and wrong-periodDays-count cases.
- Extended TestIntensities_Validate with invalid flow/cramps/headache cases.
