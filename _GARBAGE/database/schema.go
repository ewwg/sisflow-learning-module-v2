package database

import (
	"database/sql"
)

func CreateSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS datasets (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		description TEXT
	);

	CREATE TABLE IF NOT EXISTS dataset_locations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		dataset_id INTEGER NOT NULL,
		root_path TEXT NOT NULL,

		FOREIGN KEY(dataset_id)
			REFERENCES datasets(id)
	);

	CREATE TABLE IF NOT EXISTS photos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		location_id INTEGER NOT NULL,
		photo_id TEXT NOT NULL,
		file_name TEXT NOT NULL,
		relative_path TEXT,

		FOREIGN KEY(location_id)
			REFERENCES dataset_locations(id)
	);

	-- Полный исходный JSON.
	-- Ничего из него не выкидываем.
	CREATE TABLE IF NOT EXISTS photo_descriptions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		photo_id INTEGER NOT NULL,
		json_data TEXT NOT NULL,
		model TEXT,
		version TEXT,
		source_path TEXT NOT NULL,

		UNIQUE(photo_id, source_path),

		FOREIGN KEY(photo_id)
			REFERENCES photos(id)
	);

	-- =========================================================
	-- PHOTO
	-- =========================================================

	CREATE TABLE IF NOT EXISTS photo_scene (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		photo_id INTEGER NOT NULL,

		location_type TEXT,
		setting TEXT,

		FOREIGN KEY(photo_id)
			REFERENCES photos(id),

		UNIQUE(photo_id)
	);

	CREATE TABLE IF NOT EXISTS photo_scene_objects (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		photo_scene_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(photo_scene_id)
			REFERENCES photo_scene(id)
	);

	CREATE TABLE IF NOT EXISTS photo_scene_background_elements (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		photo_scene_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(photo_scene_id)
			REFERENCES photo_scene(id)
	);

	-- =========================================================
	-- COMPOSITION
	-- =========================================================

	CREATE TABLE IF NOT EXISTS photo_composition (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		photo_id INTEGER NOT NULL,

		orientation TEXT,
		framing TEXT,
		camera_angle TEXT,
		subject_position TEXT,

		FOREIGN KEY(photo_id)
			REFERENCES photos(id),

		UNIQUE(photo_id)
	);

	CREATE TABLE IF NOT EXISTS photo_composition_cropped_regions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		composition_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(composition_id)
			REFERENCES photo_composition(id)
	);

	CREATE TABLE IF NOT EXISTS photo_composition_included_regions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		composition_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(composition_id)
			REFERENCES photo_composition(id)
	);

	-- =========================================================
	-- LIGHTING
	-- =========================================================

	CREATE TABLE IF NOT EXISTS photo_lighting (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		photo_id INTEGER NOT NULL,

		source TEXT,
		direction TEXT,
		quality TEXT,
		shadows TEXT,
		highlight_behavior TEXT,

		FOREIGN KEY(photo_id)
			REFERENCES photos(id),

		UNIQUE(photo_id)
	);

	-- =========================================================
	-- COLORS
	-- =========================================================

	CREATE TABLE IF NOT EXISTS photo_colors (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		photo_id INTEGER NOT NULL,

		FOREIGN KEY(photo_id)
			REFERENCES photos(id),

		UNIQUE(photo_id)
	);

	CREATE TABLE IF NOT EXISTS photo_primary_colors (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		photo_colors_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(photo_colors_id)
			REFERENCES photo_colors(id)
	);

	CREATE TABLE IF NOT EXISTS photo_palettes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		photo_colors_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(photo_colors_id)
			REFERENCES photo_colors(id)
	);

	CREATE TABLE IF NOT EXISTS photo_color_contrasts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		photo_colors_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(photo_colors_id)
			REFERENCES photo_colors(id)
	);

	-- =========================================================
	-- VISUAL STYLE
	-- =========================================================

	CREATE TABLE IF NOT EXISTS photo_style (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		photo_id INTEGER NOT NULL,

		confidence TEXT,

		FOREIGN KEY(photo_id)
			REFERENCES photos(id),

		UNIQUE(photo_id)
	);

	CREATE TABLE IF NOT EXISTS photo_style_tags (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		photo_style_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(photo_style_id)
			REFERENCES photo_style(id)
	);

	-- =========================================================
	-- SUBJECTS
	-- =========================================================

	CREATE TABLE IF NOT EXISTS subjects (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		photo_id INTEGER NOT NULL,

		subject_id TEXT NOT NULL,
		subject_type TEXT NOT NULL,

		FOREIGN KEY(photo_id)
			REFERENCES photos(id),

		UNIQUE(photo_id, subject_id)
	);

	-- =========================================================
	-- PERSON
	-- =========================================================

	CREATE TABLE IF NOT EXISTS subject_person (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		subject_id INTEGER NOT NULL,

		FOREIGN KEY(subject_id)
			REFERENCES subjects(id),

		UNIQUE(subject_id)
	);

	-- =========================================================
	-- PERSON VISIBILITY
	-- =========================================================

	CREATE TABLE IF NOT EXISTS person_visibility (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		person_id INTEGER NOT NULL,

		FOREIGN KEY(person_id)
			REFERENCES subject_person(id),

		UNIQUE(person_id)
	);

	CREATE TABLE IF NOT EXISTS person_visible_regions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		visibility_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(visibility_id)
			REFERENCES person_visibility(id)
	);

	CREATE TABLE IF NOT EXISTS person_partial_regions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		visibility_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(visibility_id)
			REFERENCES person_visibility(id)
	);

	CREATE TABLE IF NOT EXISTS person_hidden_regions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		visibility_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(visibility_id)
			REFERENCES person_visibility(id)
	);

	-- =========================================================
	-- ANATOMY
	-- =========================================================

	CREATE TABLE IF NOT EXISTS person_anatomy (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		person_id INTEGER NOT NULL,

		FOREIGN KEY(person_id)
			REFERENCES subject_person(id),

		UNIQUE(person_id)
	);

	CREATE TABLE IF NOT EXISTS person_anatomy_parts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		anatomy_id INTEGER NOT NULL,

		part_name TEXT NOT NULL,
		visibility TEXT,
		details TEXT,

		FOREIGN KEY(anatomy_id)
			REFERENCES person_anatomy(id)
	);

	-- =========================================================
	-- POSE
	-- =========================================================

	CREATE TABLE IF NOT EXISTS person_pose (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		person_id INTEGER NOT NULL,

		body_position TEXT,
		orientation TEXT,
		torso_orientation TEXT,
		weight_distribution TEXT,

		FOREIGN KEY(person_id)
			REFERENCES subject_person(id),

		UNIQUE(person_id)
	);

	CREATE TABLE IF NOT EXISTS person_pose_arms (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		pose_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(pose_id)
			REFERENCES person_pose(id)
	);

	CREATE TABLE IF NOT EXISTS person_pose_hands (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		pose_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(pose_id)
			REFERENCES person_pose(id)
	);

	CREATE TABLE IF NOT EXISTS person_pose_legs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		pose_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(pose_id)
			REFERENCES person_pose(id)
	);

	-- =========================================================
	-- POSE BALANCE
	-- =========================================================

	CREATE TABLE IF NOT EXISTS person_pose_balance (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		person_id INTEGER NOT NULL,

		center_of_mass TEXT,
		support_leg TEXT,
		vertical_alignment TEXT,
		lean TEXT,
		body_stability TEXT,

		FOREIGN KEY(person_id)
			REFERENCES subject_person(id),

		UNIQUE(person_id)
	);

	-- =========================================================
	-- GESTURE
	-- =========================================================

	CREATE TABLE IF NOT EXISTS person_gesture (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		person_id INTEGER NOT NULL,

		gesture_type TEXT,
		gesture_description TEXT,
		interaction_with_clothing TEXT,

		FOREIGN KEY(person_id)
			REFERENCES subject_person(id),

		UNIQUE(person_id)
	);

	CREATE TABLE IF NOT EXISTS person_gesture_visual_purposes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		gesture_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(gesture_id)
			REFERENCES person_gesture(id)
	);

	-- =========================================================
	-- PERSON PRESENTATION
	-- =========================================================

	CREATE TABLE IF NOT EXISTS person_presentation (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		person_id INTEGER NOT NULL,

		confidence TEXT,
		note TEXT,

		FOREIGN KEY(person_id)
			REFERENCES subject_person(id),

		UNIQUE(person_id)
	);

	CREATE TABLE IF NOT EXISTS person_presentation_context (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		presentation_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(presentation_id)
			REFERENCES person_presentation(id)
	);

	CREATE TABLE IF NOT EXISTS person_presentation_clothing_cues (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		presentation_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(presentation_id)
			REFERENCES person_presentation(id)
	);

	-- =========================================================
	-- BODY VISUAL ANALYSIS
	-- =========================================================

	CREATE TABLE IF NOT EXISTS person_body_visual_analysis (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		person_id INTEGER NOT NULL,

		body_clothing_interaction TEXT,

		FOREIGN KEY(person_id)
			REFERENCES subject_person(id),

		UNIQUE(person_id)
	);

	CREATE TABLE IF NOT EXISTS person_body_contours (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		analysis_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(analysis_id)
			REFERENCES person_body_visual_analysis(id)
	);

	CREATE TABLE IF NOT EXISTS person_body_lines (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		analysis_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(analysis_id)
			REFERENCES person_body_visual_analysis(id)
	);

	-- =========================================================
	-- SILHOUETTE
	-- =========================================================

	CREATE TABLE IF NOT EXISTS person_silhouette (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		person_id INTEGER NOT NULL,

		FOREIGN KEY(person_id)
			REFERENCES subject_person(id),

		UNIQUE(person_id)
	);

	CREATE TABLE IF NOT EXISTS person_body_silhouette_contours (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		silhouette_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(silhouette_id)
			REFERENCES person_silhouette(id)
	);

	CREATE TABLE IF NOT EXISTS person_clothing_silhouette (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		silhouette_id INTEGER NOT NULL,

		FOREIGN KEY(silhouette_id)
			REFERENCES person_silhouette(id),

		UNIQUE(silhouette_id)
	);

	CREATE TABLE IF NOT EXISTS person_clothing_silhouette_created_by (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		clothing_silhouette_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(clothing_silhouette_id)
			REFERENCES person_clothing_silhouette(id)
	);

	CREATE TABLE IF NOT EXISTS person_combined_silhouette (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		silhouette_id INTEGER NOT NULL,

		FOREIGN KEY(silhouette_id)
			REFERENCES person_silhouette(id),

		UNIQUE(silhouette_id)
	);

	CREATE TABLE IF NOT EXISTS person_combined_silhouette_features (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		combined_silhouette_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(combined_silhouette_id)
			REFERENCES person_combined_silhouette(id)
	);

	-- =========================================================
	-- GARMENTS
	-- =========================================================

	CREATE TABLE IF NOT EXISTS garments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		subject_id INTEGER NOT NULL,

		category TEXT,
		type TEXT,
		name TEXT,
		confidence TEXT,

		fit TEXT,

		FOREIGN KEY(subject_id)
			REFERENCES subjects(id)
	);

	-- =========================================================
	-- GARMENT APPEARANCE
	-- =========================================================

	CREATE TABLE IF NOT EXISTS garment_appearance (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		garment_id INTEGER NOT NULL,

		FOREIGN KEY(garment_id)
			REFERENCES garments(id),

		UNIQUE(garment_id)
	);

	CREATE TABLE IF NOT EXISTS garment_colors (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		appearance_id INTEGER NOT NULL,

		primary_color TEXT,

		FOREIGN KEY(appearance_id)
			REFERENCES garment_appearance(id),

		UNIQUE(appearance_id)
	);

	CREATE TABLE IF NOT EXISTS garment_secondary_colors (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		colors_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(colors_id)
			REFERENCES garment_colors(id)
	);

	-- =========================================================
	-- GARMENT PATTERN
	-- =========================================================

	CREATE TABLE IF NOT EXISTS garment_patterns (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		appearance_id INTEGER NOT NULL,

		has_print BOOLEAN,
		pattern_type TEXT,
		placement TEXT,

		FOREIGN KEY(appearance_id)
			REFERENCES garment_appearance(id),

		UNIQUE(appearance_id)
	);

	-- =========================================================
	-- GARMENT TEXTURE
	-- =========================================================

	CREATE TABLE IF NOT EXISTS garment_texture (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		appearance_id INTEGER NOT NULL,

		texture_type TEXT,
		surface TEXT,

		FOREIGN KEY(appearance_id)
			REFERENCES garment_appearance(id),

		UNIQUE(appearance_id)
	);

	-- =========================================================
	-- GARMENT MATERIAL
	-- =========================================================

	CREATE TABLE IF NOT EXISTS garment_material (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		appearance_id INTEGER NOT NULL,

		value TEXT,
		confidence TEXT,

		FOREIGN KEY(appearance_id)
			REFERENCES garment_appearance(id),

		UNIQUE(appearance_id)
	);

	CREATE TABLE IF NOT EXISTS garment_material_properties (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		material_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(material_id)
			REFERENCES garment_material(id)
	);

	-- =========================================================
	-- GARMENT CONSTRUCTION
	-- =========================================================

	CREATE TABLE IF NOT EXISTS garment_construction (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		garment_id INTEGER NOT NULL,

		silhouette TEXT,
		length TEXT,
		sleeves TEXT,
		neckline TEXT,
		collar TEXT,
		waist_design TEXT,
		closure TEXT,
		pockets TEXT,
		hem TEXT,
		layers TEXT,

		FOREIGN KEY(garment_id)
			REFERENCES garments(id),

		UNIQUE(garment_id)
	);

	-- =========================================================
	-- GARMENT CONSTRUCTION DETAILS
	-- =========================================================

	CREATE TABLE IF NOT EXISTS garment_construction_components (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		construction_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(construction_id)
			REFERENCES garment_construction(id)
	);

	CREATE TABLE IF NOT EXISTS garment_construction_panels (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		construction_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(construction_id)
			REFERENCES garment_construction(id)
	);

	CREATE TABLE IF NOT EXISTS garment_construction_seams (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		construction_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(construction_id)
			REFERENCES garment_construction(id)
	);

	CREATE TABLE IF NOT EXISTS garment_construction_edges (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		construction_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(construction_id)
			REFERENCES garment_construction(id)
	);

	CREATE TABLE IF NOT EXISTS garment_construction_fasteners (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		construction_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(construction_id)
			REFERENCES garment_construction(id)
	);

	CREATE TABLE IF NOT EXISTS garment_construction_openings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		construction_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(construction_id)
			REFERENCES garment_construction(id)
	);

	CREATE TABLE IF NOT EXISTS garment_construction_structural_elements (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		construction_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(construction_id)
			REFERENCES garment_construction(id)
	);

	-- =========================================================
	-- FABRIC BEHAVIOR
	-- =========================================================

	CREATE TABLE IF NOT EXISTS garment_fabric_behavior (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		garment_id INTEGER NOT NULL,

		drape TEXT,
		stiffness TEXT,
		volume TEXT,
		movement TEXT,
		shape_change TEXT,

		FOREIGN KEY(garment_id)
			REFERENCES garments(id),

		UNIQUE(garment_id)
	);

	-- =========================================================
	-- GARMENT DETAILS
	-- =========================================================

	CREATE TABLE IF NOT EXISTS garment_design_details (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		garment_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(garment_id)
			REFERENCES garments(id)
	);

	-- =========================================================
	-- GARMENT / BODY RELATIONSHIP
	-- =========================================================

	CREATE TABLE IF NOT EXISTS garment_body_relationships (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		garment_id INTEGER NOT NULL,

		FOREIGN KEY(garment_id)
			REFERENCES garments(id)
	);

	CREATE TABLE IF NOT EXISTS garment_body_effects (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		relationship_id INTEGER NOT NULL,

		effect_type TEXT NOT NULL,

		FOREIGN KEY(relationship_id)
			REFERENCES garment_body_relationships(id)
	);

	CREATE TABLE IF NOT EXISTS garment_body_effect_causes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		effect_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(effect_id)
			REFERENCES garment_body_effects(id)
	);

	-- =========================================================
	-- GARMENT VISUAL STRATEGY
	-- =========================================================

	CREATE TABLE IF NOT EXISTS garment_visual_strategy (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		garment_id INTEGER NOT NULL,

		silhouette_strategy TEXT,
		visual_role TEXT,

		FOREIGN KEY(garment_id)
			REFERENCES garments(id),

		UNIQUE(garment_id)
	);

	CREATE TABLE IF NOT EXISTS garment_attention_control (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		strategy_id INTEGER NOT NULL,

		FOREIGN KEY(strategy_id)
			REFERENCES garment_visual_strategy(id),

		UNIQUE(strategy_id)
	);

	CREATE TABLE IF NOT EXISTS garment_attention_draws (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		attention_control_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(attention_control_id)
			REFERENCES garment_attention_control(id)
	);

	CREATE TABLE IF NOT EXISTS garment_attention_reduces (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		attention_control_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(attention_control_id)
			REFERENCES garment_attention_control(id)
	);

	CREATE TABLE IF NOT EXISTS garment_attention_mechanisms (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		attention_control_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(attention_control_id)
			REFERENCES garment_attention_control(id)
	);

	-- =========================================================
	-- RELATIONSHIPS BETWEEN SUBJECTS / OBJECTS
	-- =========================================================

	CREATE TABLE IF NOT EXISTS photo_relationships (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		photo_id INTEGER NOT NULL,

		relationship_type TEXT NOT NULL,
		subject_from TEXT,
		subject_to TEXT,
		details TEXT,

		FOREIGN KEY(photo_id)
			REFERENCES photos(id)
	);

	-- =========================================================
	-- DERIVED VISUAL EFFECTS
	-- =========================================================

	CREATE TABLE IF NOT EXISTS photo_derived_effects (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		photo_id INTEGER NOT NULL,

		effect TEXT NOT NULL,

		FOREIGN KEY(photo_id)
			REFERENCES photos(id)
	);

	CREATE TABLE IF NOT EXISTS photo_derived_effect_causes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		effect_id INTEGER NOT NULL,
		value TEXT NOT NULL,

		FOREIGN KEY(effect_id)
			REFERENCES photo_derived_effects(id)
	);

	-- =========================================================
	-- OUTFIT VISUAL ANALYSIS
	-- =========================================================

	CREATE TABLE IF NOT EXISTS outfit_visual_analysis (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		photo_id INTEGER NOT NULL,

		silhouette_relationship TEXT,
		color_relationship TEXT,
		texture_relationship TEXT,
		volume_relationship TEXT,
		layer_relationship TEXT,

		FOREIGN KEY(photo_id)
			REFERENCES photos(id),

		UNIQUE(photo_id)
	);

	-- =========================================================
	-- OUTFIT VISUAL LANGUAGE
	-- =========================================================

	CREATE TABLE IF NOT EXISTS outfit_visual_language (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		photo_id INTEGER NOT NULL,

		style_identity TEXT,
		silhouette_logic TEXT,
		attention_flow TEXT,
		balance_analysis TEXT,

		FOREIGN KEY(photo_id)
			REFERENCES photos(id),

		UNIQUE(photo_id)
	);

	-- =========================================================
	-- IMPORTED JSON FILES
	-- =========================================================

	CREATE TABLE IF NOT EXISTS imported_json_files (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		source_path TEXT NOT NULL UNIQUE,
		status TEXT NOT NULL,
		descriptions INTEGER NOT NULL DEFAULT 0,
		duplicates INTEGER NOT NULL DEFAULT 0,
		error TEXT,
		imported_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err := db.Exec(schema)
	return err
}