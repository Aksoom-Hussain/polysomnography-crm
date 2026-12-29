package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_09_000000_create_studies_table", Run: createStudiesTable},
	{Name: "2026_12_09_000001_create_audit_logs_table", Run: createAuditLogsTable},
	{Name: "2026_12_10_000000_add_analysis_to_studies_table", Run: addAnalysisToStudiesTable},
	{Name: "2026_12_10_000001_add_scoring_settings_to_studies_table", Run: addScoringSettingsToStudiesTable},
	{Name: "2026_12_10_000002_create_scoring_edits_table", Run: createScoringEditsTable},
	{Name: "2026_12_10_000003_add_biomarkers_to_studies_table", Run: addBiomarkersToStudiesTable},
	{Name: "2026_12_10_000004_create_study_attachments_table", Run: createStudyAttachmentsTable},
	{Name: "2026_12_10_000005_create_questionnaires_table", Run: createQuestionnairesTable},
	{Name: "2026_12_10_000006_add_body_measurements_to_studies_table", Run: addBodyMeasurementsToStudiesTable},
	{Name: "2026_12_10_000007_add_neck_circumference_to_studies_table", Run: addNeckCircumferenceToStudiesTable},
	{Name: "2026_12_10_000008_create_mslt_naps_table", Run: createMSLTNapsTable},
	{Name: "2026_12_10_000009_add_overnight_study_to_studies_table", Run: addOvernightStudyToStudiesTable},
	{Name: "2026_12_25_000000_create_patients_table", Run: createPatientsTable},
	{Name: "2026_12_25_000001_add_profile_to_users_table", Run: addProfileToUsersTable},
	{Name: "2026_12_25_000002_create_ai_summaries_table", Run: createAISummariesTable},
	{Name: "2026_12_28_000000_add_staging_to_scoring_edits_table", Run: addStagingToScoringEditsTable},
	{Name: "2026_12_30_000000_add_events_to_scoring_edits_table", Run: addEventsToScoringEditsTable},
	{Name: "2026_12_30_000001_drop_research_consent_from_studies_table", Run: dropResearchConsentFromStudiesTable},
	{Name: "2026_12_30_000002_use_forward_slashes_in_study_paths", Run: useForwardSlashesInStudyPaths},
}
