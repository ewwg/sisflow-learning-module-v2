package database

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
)

// ============================================================
// ROOT DOCUMENT
// ============================================================

type descriptionDocument struct {
	PhotoID        interface{}              `json:"photo_id"`
	FileName       string                   `json:"file_name"`
	PhotoAspects   photoAspects             `json:"photo_aspects"`
	Subjects       []descriptionSubject     `json:"subjects"`
	Relationships  []descriptionRelationship `json:"relationships"`
	DerivedEffects []derivedVisualEffect    `json:"derived_visual_effects"`
	OutfitAnalysis *outfitVisualAnalysis    `json:"outfit_visual_analysis"`
	OutfitLanguage *outfitVisualLanguage    `json:"outfit_visual_language"`
}

// ============================================================
// PHOTO ASPECTS
// ============================================================

type photoAspects struct {
	Scene             *sceneData             `json:"scene"`
	Composition       *compositionData       `json:"composition"`
	Lighting          *lightingData          `json:"lighting"`
	Colors            *photoColorsData       `json:"colors"`
	StyleVisualContext *styleVisualContext   `json:"style_visual_context"`
}

type sceneData struct {
	LocationType      string   `json:"location_type"`
	Setting           string   `json:"setting"`
	Objects           []string `json:"objects"`
	BackgroundElements []string `json:"background_elements"`
}

type compositionData struct {
	Orientation      string   `json:"orientation"`
	Framing          string   `json:"framing"`
	CameraAngle      string   `json:"camera_angle"`
	SubjectPosition  string   `json:"subject_position"`
	CroppedRegions   []string `json:"cropped_regions"`
	IncludedRegions  []string `json:"included_regions"`
}

type lightingData struct {
	Source            string `json:"source"`
	Direction         string `json:"direction"`
	Quality           string `json:"quality"`
	Shadows           string `json:"shadows"`
	HighlightBehavior string `json:"highlight_behavior"`
}

type photoColorsData struct {
	PrimaryColors []string `json:"primary_colors"`
	Palette       string `json:"palette"`
	Contrasts     StringList  `json:"contrasts"`
}

type styleVisualContext struct {
	Tags       []string `json:"tags"`
	Confidence string   `json:"confidence"`
}

// ============================================================
// SUBJECT
// ============================================================

type descriptionSubject struct {
	SubjectID   FlexibleID      `json:"subject_id"`
	SubjectType string      `json:"subject_type"`
	Person      *personData `json:"person"`
	Garment     *garmentData `json:"garment"`
}

// ============================================================
// PERSON
// ============================================================

type personData struct {
	Visibility          *personVisibilityData       `json:"visibility"`
	AnatomyMap          map[string]anatomyPart      `json:"anatomy_map"`
	Pose                *personPoseData             `json:"pose"`
	PoseBalance         *poseBalanceData            `json:"pose_balance"`
	GestureAnalysis     *gestureAnalysisData        `json:"gesture_analysis"`
	Presentation        *presentationData           `json:"presentation"`
	BodyVisualAnalysis  *bodyVisualAnalysisData     `json:"body_visual_analysis"`
	SilhouetteAnalysis  *silhouetteAnalysisData     `json:"silhouette_analysis"`
}

type personVisibilityData struct {
	VisibleRegions StringList `json:"visible_regions"`
	PartialRegions StringList `json:"partial_regions"`
	HiddenRegions  StringList `json:"hidden_regions"`
}

func (v *personVisibilityData) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)

	if bytes.Equal(data, []byte("null")) {
		*v = personVisibilityData{}
		return nil
	}

	var object struct {
		VisibleRegions StringList `json:"visible_regions"`
		PartialRegions StringList `json:"partial_regions"`
		HiddenRegions  StringList `json:"hidden_regions"`
	}

	if err := json.Unmarshal(data, &object); err == nil {
		*v = personVisibilityData{
			VisibleRegions: object.VisibleRegions,
			PartialRegions: object.PartialRegions,
			HiddenRegions:  object.HiddenRegions,
		}
		return nil
	}

	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		*v = personVisibilityData{
			VisibleRegions: StringList{str},
		}
		return nil
	}

	return fmt.Errorf(
		"expected visibility object or string, got %s",
		string(data),
	)
}

type anatomyPart struct {
	Visibility string   `json:"visibility"`
	Details    StringList  `json:"details"`
}

type personPoseData struct {
	BodyPosition    string   `json:"body_position"`
	Orientation     string   `json:"orientation"`
	TorsoOrientation string  `json:"torso_orientation"`
	ArmsPosition    StringList  `json:"arms_position"`
	HandsPosition   StringList  `json:"hands_position"`
	LegPosition     []string `json:"leg_position"`
	WeightDistribution string `json:"weight_distribution"`
}

type poseBalanceData struct {
	CenterOfMass string `json:"center_of_mass"`
	SupportLeg   string `json:"support_leg"`
	PostureAxis  struct {
		VerticalAlignment string `json:"vertical_alignment"`
		Lean             string `json:"lean"`
	} `json:"posture_axis"`
	BodyStability string `json:"body_stability"`
}

type gestureAnalysisData struct {
	GestureType            string   `json:"gesture_type"`
	GestureDescription     string   `json:"gesture_description"`
	InteractionWithClothing string  `json:"interaction_with_clothing"`
	VisualPurpose          StringList  `json:"visual_purpose"`
}

type presentationData struct {
	VisualContext        StringList  `json:"visual_context"`
	ClothingBasedCues   StringList  `json:"clothing_based_cues"`
	Confidence           string   `json:"confidence"`
	Note                 string   `json:"note"`
}

type bodyVisualAnalysisData struct {
	VisibleContours      []string `json:"visible_contours"`
	VisibleLines         []string `json:"visible_lines"`
	BodyClothingInteraction string `json:"body_clothing_interaction"`
}

type silhouetteAnalysisData struct {
	BodySilhouette     *bodySilhouetteData     `json:"body_silhouette"`
	ClothingSilhouette *clothingSilhouetteData `json:"clothing_silhouette"`
	CombinedSilhouette *combinedSilhouetteData `json:"combined_silhouette"`
}

type bodySilhouetteData struct {
	VisibleContours []string `json:"visible_contours"`
}

type clothingSilhouetteData struct {
	CreatedBy []string `json:"created_by"`
}

type combinedSilhouetteData struct {
	Features []string `json:"features"`
}

// ============================================================
// GARMENT
// ============================================================

type garmentData struct {
	Identification      *garmentIdentificationData `json:"identification"`
	Appearance          *garmentAppearanceData     `json:"appearance"`
	Construction        *garmentConstructionData   `json:"construction"`
	Fit                 string                     `json:"fit"`
	FabricBehavior      *fabricBehaviorData        `json:"fabric_behavior"`
	DesignDetails       StringList                    `json:"design_details"`
	GarmentBodyRelation *garmentBodyRelationData   `json:"garment_body_relationship"`
	VisualStrategy      *visualStrategyData        `json:"visual_strategy"`
}

type garmentIdentificationData struct {
	Category    string `json:"category"`
	Type        string `json:"type"`
	Name        string `json:"name"`
	Confidence  string `json:"confidence"`
}

type garmentAppearanceData struct {
	Colors    *garmentColorsData   `json:"colors"`
	Pattern   *garmentPatternData  `json:"pattern"`
	Texture   *garmentTextureData  `json:"texture"`
	Material  *garmentMaterialData `json:"material"`
	Finish    string               `json:"finish"`
}

type garmentColorsData struct {
	Primary   string   `json:"primary"`
	Secondary []string `json:"secondary"`
}

type garmentPatternData struct {
	HasPrint    bool   `json:"has_print"`
	PatternType string `json:"pattern_type"`
	Placement   string `json:"placement"`
}

type garmentTextureData struct {
	TextureType string `json:"texture_type"`
	Surface     string `json:"surface"`
}

type garmentMaterialData struct {
	Value             string   `json:"value"`
	Confidence        string   `json:"confidence"`
	ObservedProperties []string `json:"observed_properties"`
}

type garmentConstructionData struct {
	Silhouette        string                  `json:"silhouette"`
	Length            string                  `json:"length"`
	Sleeves           string                  `json:"sleeves"`
	Neckline          string                  `json:"neckline"`
	Collar            string                  `json:"collar"`
	WaistDesign       string                  `json:"waist_design"`
	Closure           string                  `json:"closure"`
	Pockets           string                  `json:"pockets"`
	Hem               string                  `json:"hem"`
	Layers            string                  `json:"layers"`
	ConstructionDetails *constructionDetailsData `json:"construction_details"`
}

type constructionDetailsData struct {
	Components        []string `json:"components"`
	Panels            []string `json:"panels"`
	Seams             []string `json:"seams"`
	Edges             []string `json:"edges"`
	Fasteners         []string `json:"fasteners"`
	Openings          []string `json:"openings"`
	StructuralElements []string `json:"structural_elements"`
}

type fabricBehaviorData struct {
	Drape      string `json:"drape"`
	Stiffness  string `json:"stiffness"`
	Volume     string `json:"volume"`
	Movement   string `json:"movement"`
	ShapeChange string `json:"shape_change"`
}

type garmentBodyRelationData struct {
	ObservedEffects []garmentBodyEffect `json:"observed_effects"`
}

type garmentBodyEffect struct {
	Type          string   `json:"type"`
	VisibleCauses []string `json:"visible_causes"`
}

type visualStrategyData struct {
	SilhouetteStrategy string                `json:"silhouette_strategy"`
	VisualRole         string                `json:"visual_role"`
	AttentionControl   *attentionControlData `json:"attention_control"`
}

type attentionControlData struct {
	DrawsAttentionTo    []string `json:"draws_attention_to"`
	ReducesAttentionFrom []string `json:"reduces_attention_from"`
	Mechanisms          []string `json:"mechanisms"`
}

// ============================================================
// RELATIONSHIPS
// ============================================================

type descriptionRelationship struct {
	Type        string `json:"type"`
	SubjectFrom string `json:"subject_from"`
	SubjectTo   string `json:"subject_to"`
	Details     string `json:"details"`
}

// ============================================================
// DERIVED EFFECTS
// ============================================================

type derivedVisualEffect struct {
	Effect  string   `json:"effect"`
	Causes  []string `json:"causes"`
}

// ============================================================
// OUTFIT
// ============================================================

type outfitVisualAnalysis struct {
	SilhouetteRelationship string `json:"silhouette_relationship"`
	ColorRelationship      string `json:"color_relationship"`
	TextureRelationship    string `json:"texture_relationship"`
	VolumeRelationship     string `json:"volume_relationship"`
	LayerRelationship      string `json:"layer_relationship"`
}

type outfitVisualLanguage struct {
	StyleIdentity    string `json:"style_identity"`
	SilhouetteLogic  string `json:"silhouette_logic"`
	AttentionFlow    string `json:"attention_flow"`
	BalanceAnalysis  string `json:"balance_analysis"`
}

// ============================================================
// ENTRY POINT
// ============================================================

func IndexPhotoDescription(
	db *sql.DB,
	photoID int64,
	descriptionID int64,
	jsonData string,
) error {

	var document descriptionDocument

	if err := json.Unmarshal(
		[]byte(jsonData),
		&document,
	); err != nil {
		return fmt.Errorf(
			"decode description %d: %w",
			descriptionID,
			err,
		)
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if err = indexPhotoAspects(
		tx,
		photoID,
		descriptionID,
		&document.PhotoAspects,
	); err != nil {
		return err
	}

	for _, subject := range document.Subjects {
		if err = indexSubject(
			tx,
			photoID,
			descriptionID,
			&subject,
		); err != nil {
			return err
		}
	}

	for _, relationship := range document.Relationships {
		if err = indexRelationship(
			tx,
			photoID,
			descriptionID,
			&relationship,
		); err != nil {
			return err
		}
	}

	for _, effect := range document.DerivedEffects {
		if err = indexDerivedEffect(
			tx,
			photoID,
			descriptionID,
			&effect,
		); err != nil {
			return err
		}
	}

	if document.OutfitAnalysis != nil {
		if err = indexOutfitAnalysis(
			tx,
			photoID,
			descriptionID,
			document.OutfitAnalysis,
		); err != nil {
			return err
		}
	}

	if document.OutfitLanguage != nil {
		if err = indexOutfitLanguage(
			tx,
			photoID,
			descriptionID,
			document.OutfitLanguage,
		); err != nil {
			return err
		}
	}

	if err = tx.Commit(); err != nil {
		return err
	}

	return nil
}

// ============================================================
// PHOTO ASPECTS
// ============================================================

func indexPhotoAspects(
	tx *sql.Tx,
	photoID int64,
	descriptionID int64,
	aspects *photoAspects,
) error {

	if aspects.Scene != nil {
		if err := indexScene(
			tx,
			photoID,
			descriptionID,
			aspects.Scene,
		); err != nil {
			return err
		}
	}

	if aspects.Composition != nil {
		if err := indexComposition(
			tx,
			photoID,
			descriptionID,
			aspects.Composition,
		); err != nil {
			return err
		}
	}

	if aspects.Lighting != nil {
		if err := indexLighting(
			tx,
			photoID,
			descriptionID,
			aspects.Lighting,
		); err != nil {
			return err
		}
	}

	if aspects.Colors != nil {
		if err := indexPhotoColors(
			tx,
			photoID,
			descriptionID,
			aspects.Colors,
		); err != nil {
			return err
		}
	}

	if aspects.StyleVisualContext != nil {
		if err := indexPhotoStyle(
			tx,
			photoID,
			descriptionID,
			aspects.StyleVisualContext,
		); err != nil {
			return err
		}
	}

	return nil
}

// ============================================================
// SCENE
// ============================================================

func indexScene(
	tx *sql.Tx,
	photoID int64,
	descriptionID int64,
	scene *sceneData,
) error {

	result, err := tx.Exec(`
		INSERT INTO photo_scene (
			photo_id,
			description_id,
			location_type,
			setting
		)
		VALUES (?, ?, ?, ?)
	`,
		photoID,
		descriptionID,
		scene.LocationType,
		scene.Setting,
	)
	if err != nil {
		return err
	}

	sceneID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	for _, value := range scene.Objects {
		if _, err := tx.Exec(`
			INSERT INTO photo_scene_objects (
				scene_id,
				value
			)
			VALUES (?, ?)
		`,
			sceneID,
			value,
		); err != nil {
			return err
		}
	}

	for _, value := range scene.BackgroundElements {
		if _, err := tx.Exec(`
			INSERT INTO photo_scene_background_elements (
				scene_id,
				value
			)
			VALUES (?, ?)
		`,
			sceneID,
			value,
		); err != nil {
			return err
		}
	}

	return nil
}

// ============================================================
// COMPOSITION
// ============================================================

func indexComposition(
	tx *sql.Tx,
	photoID int64,
	descriptionID int64,
	data *compositionData,
) error {

	result, err := tx.Exec(`
		INSERT INTO photo_composition (
			photo_id,
			description_id,
			orientation,
			framing,
			camera_angle,
			subject_position
		)
		VALUES (?, ?, ?, ?, ?, ?)
	`,
		photoID,
		descriptionID,
		data.Orientation,
		data.Framing,
		data.CameraAngle,
		data.SubjectPosition,
	)
	if err != nil {
		return err
	}

	compositionID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	for _, value := range data.CroppedRegions {
		if _, err := tx.Exec(`
			INSERT INTO photo_composition_cropped_regions (
				composition_id,
				value
			)
			VALUES (?, ?)
		`,
			compositionID,
			value,
		); err != nil {
			return err
		}
	}

	for _, value := range data.IncludedRegions {
		if _, err := tx.Exec(`
			INSERT INTO photo_composition_included_regions (
				composition_id,
				value
			)
			VALUES (?, ?)
		`,
			compositionID,
			value,
		); err != nil {
			return err
		}
	}

	return nil
}

// ============================================================
// LIGHTING
// ============================================================

func indexLighting(
	tx *sql.Tx,
	photoID int64,
	descriptionID int64,
	data *lightingData,
) error {

	_, err := tx.Exec(`
		INSERT INTO photo_lighting (
			photo_id,
			description_id,
			source,
			direction,
			quality,
			shadows,
			highlight_behavior
		)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`,
		photoID,
		descriptionID,
		data.Source,
		data.Direction,
		data.Quality,
		data.Shadows,
		data.HighlightBehavior,
	)

	return err
}

// ============================================================
// PHOTO COLORS
// ============================================================

func indexPhotoColors(
	tx *sql.Tx,
	photoID int64,
	descriptionID int64,
	data *photoColorsData,
) error {

	result, err := tx.Exec(`
		INSERT INTO photo_colors (
			photo_id,
			description_id
		)
		VALUES (?, ?)
	`,
		photoID,
		descriptionID,
	)
	if err != nil {
		return err
	}

	colorsID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	for _, value := range data.PrimaryColors {
		if _, err := tx.Exec(`
			INSERT INTO photo_primary_colors (
				colors_id,
				value
			)
			VALUES (?, ?)
		`,
			colorsID,
			value,
		); err != nil {
			return err
		}
	}

	for _, value := range data.Palette {
		if _, err := tx.Exec(`
			INSERT INTO photo_palettes (
				colors_id,
				value
			)
			VALUES (?, ?)
		`,
			colorsID,
			value,
		); err != nil {
			return err
		}
	}

	for _, value := range data.Contrasts {
		if _, err := tx.Exec(`
			INSERT INTO photo_color_contrasts (
				colors_id,
				value
			)
			VALUES (?, ?)
		`,
			colorsID,
			value,
		); err != nil {
			return err
		}
	}

	return nil
}

// ============================================================
// PHOTO STYLE
// ============================================================

func indexPhotoStyle(
	tx *sql.Tx,
	photoID int64,
	descriptionID int64,
	data *styleVisualContext,
) error {

	result, err := tx.Exec(`
		INSERT INTO photo_style (
			photo_id,
			description_id,
			confidence
		)
		VALUES (?, ?, ?)
	`,
		photoID,
		descriptionID,
		data.Confidence,
	)
	if err != nil {
		return err
	}

	styleID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	for _, tag := range data.Tags {
		if _, err := tx.Exec(`
			INSERT INTO photo_style_tags (
				style_id,
				value
			)
			VALUES (?, ?)
		`,
			styleID,
			tag,
		); err != nil {
			return err
		}
	}

	return nil
}

// ============================================================
// SUBJECT
// ============================================================
func indexSubject(
	tx *sql.Tx,
	photoID int64,
	descriptionID int64,
	subject *descriptionSubject,
) error {

	subjectID, err := subject.SubjectID.Int64()
	if err != nil {
		return fmt.Errorf(
			"invalid subject_id %q: %w",
			subject.SubjectID,
			err,
		)
	}

	if subjectID == 0 {
		return fmt.Errorf("subject_id is empty or invalid")
	}

	_, err = tx.Exec(`
		INSERT INTO subjects (
			photo_id,
			description_id,
			subject_id,
			subject_type
		)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(description_id, subject_id)
		DO UPDATE SET
			subject_type = excluded.subject_type
	`,
		photoID,
		descriptionID,
		subjectID,
		subject.SubjectType,
	)

	if err != nil {
		return fmt.Errorf(
			"insert subject %d: %w",
			subjectID,
			err,
		)
	}

	switch subject.SubjectType {

	case "person":
		if subject.Person == nil {
			return nil
		}

		return indexPerson(
			tx,
			photoID,
			descriptionID,
			subject.Person,
		)

	case "garment":
		if subject.Garment == nil {
			return nil
		}

		return indexGarment(
			tx,
			photoID,
			descriptionID,
			subject.Garment,
		)

	default:
		return nil
	}
}

// ============================================================
// PERSON
// ============================================================

func indexPerson(
	tx *sql.Tx,
	subjectID int64,
	descriptionID int64,
	person *personData,
) error {

	if _, err := tx.Exec(`
		INSERT INTO subject_person (
			subject_id,
			description_id
		)
		VALUES (?, ?)
	`,
		subjectID,
		descriptionID,
	); err != nil {
		return err
	}

	if person.Visibility != nil {
		if err := indexPersonVisibility(
			tx,
			subjectID,
			person.Visibility,
		); err != nil {
			return err
		}
	}

	if len(person.AnatomyMap) > 0 {
		if err := indexPersonAnatomy(
			tx,
			subjectID,
			person.AnatomyMap,
		); err != nil {
			return err
		}
	}

	if person.Pose != nil {
		if err := indexPersonPose(
			tx,
			subjectID,
			person.Pose,
		); err != nil {
			return err
		}
	}

	if person.PoseBalance != nil {
		if err := indexPersonPoseBalance(
			tx,
			subjectID,
			person.PoseBalance,
		); err != nil {
			return err
		}
	}

	if person.GestureAnalysis != nil {
		if err := indexPersonGesture(
			tx,
			subjectID,
			person.GestureAnalysis,
		); err != nil {
			return err
		}
	}

	if person.Presentation != nil {
		if err := indexPersonPresentation(
			tx,
			subjectID,
			person.Presentation,
		); err != nil {
			return err
		}
	}

	if person.BodyVisualAnalysis != nil {
		if err := indexBodyVisualAnalysis(
			tx,
			subjectID,
			person.BodyVisualAnalysis,
		); err != nil {
			return err
		}
	}

	if person.SilhouetteAnalysis != nil {
		if err := indexSilhouetteAnalysis(
			tx,
			subjectID,
			person.SilhouetteAnalysis,
		); err != nil {
			return err
		}
	}

	return nil
}

// ============================================================
// PERSON VISIBILITY
// ============================================================

func indexPersonVisibility(
	tx *sql.Tx,
	subjectID int64,
	data *personVisibilityData,
) error {

	result, err := tx.Exec(`
		INSERT INTO person_visibility (
			subject_id
		)
		VALUES (?)
	`,
		subjectID,
	)
	if err != nil {
		return err
	}

	visibilityID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	for _, value := range data.VisibleRegions {
		if _, err := tx.Exec(`
			INSERT INTO person_visible_regions (
				visibility_id,
				value
			)
			VALUES (?, ?)
		`,
			visibilityID,
			value,
		); err != nil {
			return err
		}
	}

	for _, value := range data.PartialRegions {
		if _, err := tx.Exec(`
			INSERT INTO person_partial_regions (
				visibility_id,
				value
			)
			VALUES (?, ?)
		`,
			visibilityID,
			value,
		); err != nil {
			return err
		}
	}

	for _, value := range data.HiddenRegions {
		if _, err := tx.Exec(`
			INSERT INTO person_hidden_regions (
				visibility_id,
				value
			)
			VALUES (?, ?)
		`,
			visibilityID,
			value,
		); err != nil {
			return err
		}
	}

	return nil
}

// ============================================================
// PERSON ANATOMY
// ============================================================

func indexPersonAnatomy(
	tx *sql.Tx,
	subjectID int64,
	data map[string]anatomyPart,
) error {

	for partName, part := range data {

		result, err := tx.Exec(`
			INSERT INTO person_anatomy (
				subject_id,
				part_name,
				visibility
			)
			VALUES (?, ?, ?)
		`,
			subjectID,
			partName,
			part.Visibility,
		)
		if err != nil {
			return err
		}

		anatomyID, err := result.LastInsertId()
		if err != nil {
			return err
		}

		for _, detail := range part.Details {
			if _, err := tx.Exec(`
				INSERT INTO person_anatomy_parts (
					anatomy_id,
					value
				)
				VALUES (?, ?)
			`,
				anatomyID,
				detail,
			); err != nil {
				return err
			}
		}
	}

	return nil
}

// ============================================================
// PERSON POSE
// ============================================================

func indexPersonPose(
	tx *sql.Tx,
	subjectID int64,
	data *personPoseData,
) error {

	result, err := tx.Exec(`
		INSERT INTO person_pose (
			subject_id,
			body_position,
			orientation,
			torso_orientation,
			weight_distribution
		)
		VALUES (?, ?, ?, ?, ?)
	`,
		subjectID,
		data.BodyPosition,
		data.Orientation,
		data.TorsoOrientation,
		data.WeightDistribution,
	)
	if err != nil {
		return err
	}

	poseID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	for _, value := range data.ArmsPosition {
		if _, err := tx.Exec(`
			INSERT INTO person_pose_arms (
				pose_id,
				value
			)
			VALUES (?, ?)
		`,
			poseID,
			value,
		); err != nil {
			return err
		}
	}

	for _, value := range data.HandsPosition {
		if _, err := tx.Exec(`
			INSERT INTO person_pose_hands (
				pose_id,
				value
			)
			VALUES (?, ?)
		`,
			poseID,
			value,
		); err != nil {
			return err
		}
	}

	for _, value := range data.LegPosition {
		if _, err := tx.Exec(`
			INSERT INTO person_pose_legs (
				pose_id,
				value
			)
			VALUES (?, ?)
		`,
			poseID,
			value,
		); err != nil {
			return err
		}
	}

	return nil
}

// ============================================================
// POSE BALANCE
// ============================================================

func indexPersonPoseBalance(
	tx *sql.Tx,
	subjectID int64,
	data *poseBalanceData,
) error {

	_, err := tx.Exec(`
		INSERT INTO person_pose_balance (
			subject_id,
			center_of_mass,
			support_leg,
			vertical_alignment,
			lean,
			body_stability
		)
		VALUES (?, ?, ?, ?, ?, ?)
	`,
		subjectID,
		data.CenterOfMass,
		data.SupportLeg,
		data.PostureAxis.VerticalAlignment,
		data.PostureAxis.Lean,
		data.BodyStability,
	)

	return err
}

// ============================================================
// GESTURE
// ============================================================

func indexPersonGesture(
	tx *sql.Tx,
	subjectID int64,
	data *gestureAnalysisData,
) error {

	result, err := tx.Exec(`
		INSERT INTO person_gesture (
			subject_id,
			gesture_type,
			gesture_description,
			interaction_with_clothing
		)
		VALUES (?, ?, ?, ?)
	`,
		subjectID,
		data.GestureType,
		data.GestureDescription,
		data.InteractionWithClothing,
	)
	if err != nil {
		return err
	}

	gestureID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	for _, value := range data.VisualPurpose {
		if _, err := tx.Exec(`
			INSERT INTO person_gesture_visual_purposes (
				gesture_id,
				value
			)
			VALUES (?, ?)
		`,
			gestureID,
			value,
		); err != nil {
			return err
		}
	}

	return nil
}

// ============================================================
// PRESENTATION
// ============================================================

func indexPersonPresentation(
	tx *sql.Tx,
	subjectID int64,
	data *presentationData,
) error {

	result, err := tx.Exec(`
		INSERT INTO person_presentation (
			subject_id,
			confidence,
			note
		)
		VALUES (?, ?, ?)
	`,
		subjectID,
		data.Confidence,
		data.Note,
	)
	if err != nil {
		return err
	}

	presentationID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	for _, value := range data.VisualContext {
		if _, err := tx.Exec(`
			INSERT INTO person_presentation_context (
				presentation_id,
				value
			)
			VALUES (?, ?)
		`,
			presentationID,
			value,
		); err != nil {
			return err
		}
	}

	for _, value := range data.ClothingBasedCues {
		if _, err := tx.Exec(`
			INSERT INTO person_presentation_clothing_cues (
				presentation_id,
				value
			)
			VALUES (?, ?)
		`,
			presentationID,
			value,
		); err != nil {
			return err
		}
	}

	return nil
}

// ============================================================
// BODY VISUAL ANALYSIS
// ============================================================

func indexBodyVisualAnalysis(
	tx *sql.Tx,
	subjectID int64,
	data *bodyVisualAnalysisData,
) error {

	result, err := tx.Exec(`
		INSERT INTO person_body_visual_analysis (
			subject_id,
			body_clothing_interaction
		)
		VALUES (?, ?)
	`,
		subjectID,
		data.BodyClothingInteraction,
	)
	if err != nil {
		return err
	}

	analysisID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	for _, value := range data.VisibleContours {
		if _, err := tx.Exec(`
			INSERT INTO person_body_contours (
				analysis_id,
				value
			)
			VALUES (?, ?)
		`,
			analysisID,
			value,
		); err != nil {
			return err
		}
	}

	for _, value := range data.VisibleLines {
		if _, err := tx.Exec(`
			INSERT INTO person_body_lines (
				analysis_id,
				value
			)
			VALUES (?, ?)
		`,
			analysisID,
			value,
		); err != nil {
			return err
		}
	}

	return nil
}

// ============================================================
// SILHOUETTE
// ============================================================

func indexSilhouetteAnalysis(
	tx *sql.Tx,
	subjectID int64,
	data *silhouetteAnalysisData,
) error {

	result, err := tx.Exec(`
		INSERT INTO person_silhouette (
			subject_id
		)
		VALUES (?)
	`,
		subjectID,
	)
	if err != nil {
		return err
	}

	silhouetteID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	if data.BodySilhouette != nil {
		result, err := tx.Exec(`
			INSERT INTO person_body_silhouette_contours (
				silhouette_id
			)
			VALUES (?)
		`,
			silhouetteID,
		)
		if err != nil {
			return err
		}

		bodyID, err := result.LastInsertId()
		if err != nil {
			return err
		}

		for _, value := range data.BodySilhouette.VisibleContours {
			if _, err := tx.Exec(`
				INSERT INTO person_body_silhouette_contours (
					silhouette_id,
					value
				)
				VALUES (?, ?)
			`,
				silhouetteID,
				value,
			); err != nil {
				return err
			}
		}

		_ = bodyID
	}

	if data.ClothingSilhouette != nil {
		for _, value := range data.ClothingSilhouette.CreatedBy {
			if _, err := tx.Exec(`
				INSERT INTO person_clothing_silhouette_created_by (
					silhouette_id,
					value
				)
				VALUES (?, ?)
			`,
				silhouetteID,
				value,
			); err != nil {
				return err
			}
		}
	}

	if data.CombinedSilhouette != nil {
		for _, value := range data.CombinedSilhouette.Features {
			if _, err := tx.Exec(`
				INSERT INTO person_combined_silhouette_features (
					silhouette_id,
					value
				)
				VALUES (?, ?)
			`,
				silhouetteID,
				value,
			); err != nil {
				return err
			}
		}
	}

	return nil
}

// ============================================================
// GARMENT
// ============================================================

func indexGarment(
	tx *sql.Tx,
	subjectID int64,
	descriptionID int64,
	data *garmentData,
) error {

	result, err := tx.Exec(`
		INSERT INTO garments (
			subject_id,
			description_id
		)
		VALUES (?, ?)
	`,
		subjectID,
		descriptionID,
	)
	if err != nil {
		return err
	}

	garmentID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	if data.Identification != nil {
		if err := indexGarmentIdentification(
			tx,
			garmentID,
			data.Identification,
		); err != nil {
			return err
		}
	}

	if data.Appearance != nil {
		if err := indexGarmentAppearance(
			tx,
			garmentID,
			data.Appearance,
		); err != nil {
			return err
		}
	}

	if data.Construction != nil {
		if err := indexGarmentConstruction(
			tx,
			garmentID,
			data.Construction,
		); err != nil {
			return err
		}
	}

	if err := indexGarmentFit(
		tx,
		garmentID,
		data.Fit,
	); err != nil {
		return err
	}

	if data.FabricBehavior != nil {
		if err := indexGarmentFabricBehavior(
			tx,
			garmentID,
			data.FabricBehavior,
		); err != nil {
			return err
		}
	}

	if err := indexGarmentDesignDetails(
		tx,
		garmentID,
		data.DesignDetails,
	); err != nil {
		return err
	}

	if data.GarmentBodyRelation != nil {
		if err := indexGarmentBodyRelation(
			tx,
			garmentID,
			data.GarmentBodyRelation,
		); err != nil {
			return err
		}
	}

	if data.VisualStrategy != nil {
		if err := indexGarmentVisualStrategy(
			tx,
			garmentID,
			data.VisualStrategy,
		); err != nil {
			return err
		}
	}

	return nil
}

// ============================================================
// GARMENT IDENTIFICATION
// ============================================================

func indexGarmentIdentification(
	tx *sql.Tx,
	garmentID int64,
	data *garmentIdentificationData,
) error {

	_, err := tx.Exec(`
		INSERT INTO garment_appearance (
			garment_id,
			category,
			type,
			name,
			confidence
		)
		VALUES (?, ?, ?, ?, ?)
	`,
		garmentID,
		data.Category,
		data.Type,
		data.Name,
		data.Confidence,
	)

	return err
}

// ============================================================
// GARMENT APPEARANCE
// ============================================================

func indexGarmentAppearance(
	tx *sql.Tx,
	garmentID int64,
	data *garmentAppearanceData,
) error {

	if data.Colors != nil {
		if err := indexGarmentColors(
			tx,
			garmentID,
			data.Colors,
		); err != nil {
			return err
		}
	}

	if data.Pattern != nil {
		if _, err := tx.Exec(`
			INSERT INTO garment_patterns (
				garment_id,
				has_print,
				pattern_type,
				placement
			)
			VALUES (?, ?, ?, ?)
		`,
			garmentID,
			data.Pattern.HasPrint,
			data.Pattern.PatternType,
			data.Pattern.Placement,
		); err != nil {
			return err
		}
	}

	if data.Texture != nil {
		if _, err := tx.Exec(`
			INSERT INTO garment_texture (
				garment_id,
				texture_type,
				surface
			)
			VALUES (?, ?, ?)
		`,
			garmentID,
			data.Texture.TextureType,
			data.Texture.Surface,
		); err != nil {
			return err
		}
	}

	if data.Material != nil {
		result, err := tx.Exec(`
			INSERT INTO garment_material (
				garment_id,
				value,
				confidence
			)
			VALUES (?, ?, ?)
		`,
			garmentID,
			data.Material.Value,
			data.Material.Confidence,
		)
		if err != nil {
			return err
		}

		materialID, err := result.LastInsertId()
		if err != nil {
			return err
		}

		for _, value := range data.Material.ObservedProperties {
			if _, err := tx.Exec(`
				INSERT INTO garment_material_properties (
					material_id,
					value
				)
				VALUES (?, ?)
			`,
				materialID,
				value,
			); err != nil {
				return err
			}
		}
	}

	if _, err := tx.Exec(`
		INSERT INTO garment_appearance (
			garment_id,
			finish
		)
		VALUES (?, ?)
	`,
		garmentID,
		data.Finish,
	); err != nil {
		return err
	}

	return nil
}

func indexGarmentColors(
	tx *sql.Tx,
	garmentID int64,
	data *garmentColorsData,
) error {

	result, err := tx.Exec(`
		INSERT INTO garment_colors (
			garment_id,
			primary_color
		)
		VALUES (?, ?)
	`,
		garmentID,
		data.Primary,
	)
	if err != nil {
		return err
	}

	colorID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	for _, value := range data.Secondary {
		if _, err := tx.Exec(`
			INSERT INTO garment_secondary_colors (
				color_id,
				value
			)
			VALUES (?, ?)
		`,
			colorID,
			value,
		); err != nil {
			return err
		}
	}

	return nil
}

// ============================================================
// GARMENT CONSTRUCTION
// ============================================================

func indexGarmentConstruction(
	tx *sql.Tx,
	garmentID int64,
	data *garmentConstructionData,
) error {

	result, err := tx.Exec(`
		INSERT INTO garment_construction (
			garment_id,
			silhouette,
			length,
			sleeves,
			neckline,
			collar,
			waist_design,
			closure,
			pockets,
			hem,
			layers
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		garmentID,
		data.Silhouette,
		data.Length,
		data.Sleeves,
		data.Neckline,
		data.Collar,
		data.WaistDesign,
		data.Closure,
		data.Pockets,
		data.Hem,
		data.Layers,
	)
	if err != nil {
		return err
	}

	constructionID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	if data.ConstructionDetails == nil {
		return nil
	}

	for _, value := range data.ConstructionDetails.Components {
		if _, err := tx.Exec(`
			INSERT INTO garment_construction_components (
				construction_id,
				value
			)
			VALUES (?, ?)
		`,
			constructionID,
			value,
		); err != nil {
			return err
		}
	}

	for _, value := range data.ConstructionDetails.Panels {
		if _, err := tx.Exec(`
			INSERT INTO garment_construction_panels (
				construction_id,
				value
			)
			VALUES (?, ?)
		`,
			constructionID,
			value,
		); err != nil {
			return err
		}
	}

	for _, value := range data.ConstructionDetails.Seams {
		if _, err := tx.Exec(`
			INSERT INTO garment_construction_seams (
				construction_id,
				value
			)
			VALUES (?, ?)
		`,
			constructionID,
			value,
		); err != nil {
			return err
		}
	}

	for _, value := range data.ConstructionDetails.Edges {
		if _, err := tx.Exec(`
			INSERT INTO garment_construction_edges (
				construction_id,
				value
			)
			VALUES (?, ?)
		`,
			constructionID,
			value,
		); err != nil {
			return err
		}
	}

	for _, value := range data.ConstructionDetails.Fasteners {
		if _, err := tx.Exec(`
			INSERT INTO garment_construction_fasteners (
				construction_id,
				value
			)
			VALUES (?, ?)
		`,
			constructionID,
			value,
		); err != nil {
			return err
		}
	}

	for _, value := range data.ConstructionDetails.Openings {
		if _, err := tx.Exec(`
			INSERT INTO garment_construction_openings (
				construction_id,
				value
			)
			VALUES (?, ?)
		`,
			constructionID,
			value,
		); err != nil {
			return err
		}
	}

	for _, value := range data.ConstructionDetails.StructuralElements {
		if _, err := tx.Exec(`
			INSERT INTO garment_construction_structural_elements (
				construction_id,
				value
			)
			VALUES (?, ?)
		`,
			constructionID,
			value,
		); err != nil {
			return err
		}
	}

	return nil
}

// ============================================================
// GARMENT FIT
// ============================================================

func indexGarmentFit(
	tx *sql.Tx,
	garmentID int64,
	fit string,
) error {

	_, err := tx.Exec(`
		UPDATE garments
		SET fit = ?
		WHERE id = ?
	`,
		fit,
		garmentID,
	)

	return err
}

// ============================================================
// FABRIC BEHAVIOR
// ============================================================

func indexGarmentFabricBehavior(
	tx *sql.Tx,
	garmentID int64,
	data *fabricBehaviorData,
) error {

	_, err := tx.Exec(`
		INSERT INTO garment_fabric_behavior (
			garment_id,
			drape,
			stiffness,
			volume,
			movement,
			shape_change
		)
		VALUES (?, ?, ?, ?, ?, ?)
	`,
		garmentID,
		data.Drape,
		data.Stiffness,
		data.Volume,
		data.Movement,
		data.ShapeChange,
	)

	return err
}

// ============================================================
// DESIGN DETAILS
// ============================================================

func indexGarmentDesignDetails(
	tx *sql.Tx,
	garmentID int64,
	values []string,
) error {

	for _, value := range values {
		if _, err := tx.Exec(`
			INSERT INTO garment_design_details (
				garment_id,
				value
			)
			VALUES (?, ?)
		`,
			garmentID,
			value,
		); err != nil {
			return err
		}
	}

	return nil
}

// ============================================================
// GARMENT ↔ BODY
// ============================================================

func indexGarmentBodyRelation(
	tx *sql.Tx,
	garmentID int64,
	data *garmentBodyRelationData,
) error {

	for _, effect := range data.ObservedEffects {

		result, err := tx.Exec(`
			INSERT INTO garment_body_relationships (
				garment_id,
				effect_type
			)
			VALUES (?, ?)
		`,
			garmentID,
			effect.Type,
		)
		if err != nil {
			return err
		}

		effectID, err := result.LastInsertId()
		if err != nil {
			return err
		}

		for _, cause := range effect.VisibleCauses {
			if _, err := tx.Exec(`
				INSERT INTO garment_body_effect_causes (
					effect_id,
					value
				)
				VALUES (?, ?)
			`,
				effectID,
				cause,
			); err != nil {
				return err
			}
		}
	}

	return nil
}

// ============================================================
// VISUAL STRATEGY
// ============================================================

func indexGarmentVisualStrategy(
	tx *sql.Tx,
	garmentID int64,
	data *visualStrategyData,
) error {

	result, err := tx.Exec(`
		INSERT INTO garment_visual_strategy (
			garment_id,
			silhouette_strategy,
			visual_role
		)
		VALUES (?, ?, ?)
	`,
		garmentID,
		data.SilhouetteStrategy,
		data.VisualRole,
	)
	if err != nil {
		return err
	}

	strategyID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	if data.AttentionControl == nil {
		return nil
	}

	for _, value := range data.AttentionControl.DrawsAttentionTo {
		if _, err := tx.Exec(`
			INSERT INTO garment_attention_draws (
				strategy_id,
				value
			)
			VALUES (?, ?)
		`,
			strategyID,
			value,
		); err != nil {
			return err
		}
	}

	for _, value := range data.AttentionControl.ReducesAttentionFrom {
		if _, err := tx.Exec(`
			INSERT INTO garment_attention_reduces (
				strategy_id,
				value
			)
			VALUES (?, ?)
		`,
			strategyID,
			value,
		); err != nil {
			return err
		}
	}

	for _, value := range data.AttentionControl.Mechanisms {
		if _, err := tx.Exec(`
			INSERT INTO garment_attention_mechanisms (
				strategy_id,
				value
			)
			VALUES (?, ?)
		`,
			strategyID,
			value,
		); err != nil {
			return err
		}
	}

	return nil
}

// ============================================================
// RELATIONSHIPS
// ============================================================

func indexRelationship(
	tx *sql.Tx,
	photoID int64,
	descriptionID int64,
	data *descriptionRelationship,
) error {

	_, err := tx.Exec(`
		INSERT INTO photo_relationships (
			photo_id,
			description_id,
			type,
			subject_from,
			subject_to,
			details
		)
		VALUES (?, ?, ?, ?, ?, ?)
	`,
		photoID,
		descriptionID,
		data.Type,
		data.SubjectFrom,
		data.SubjectTo,
		data.Details,
	)

	return err
}

// ============================================================
// DERIVED EFFECT
// ============================================================

func indexDerivedEffect(
	tx *sql.Tx,
	photoID int64,
	descriptionID int64,
	data *derivedVisualEffect,
) error {

	result, err := tx.Exec(`
		INSERT INTO photo_derived_effects (
			photo_id,
			description_id,
			effect
		)
		VALUES (?, ?, ?)
	`,
		photoID,
		descriptionID,
		data.Effect,
	)
	if err != nil {
		return err
	}

	effectID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	for _, cause := range data.Causes {
		if _, err := tx.Exec(`
			INSERT INTO photo_derived_effect_causes (
				effect_id,
				value
			)
			VALUES (?, ?)
		`,
			effectID,
			cause,
		); err != nil {
			return err
		}
	}

	return nil
}

// ============================================================
// OUTFIT ANALYSIS
// ============================================================

func indexOutfitAnalysis(
	tx *sql.Tx,
	photoID int64,
	descriptionID int64,
	data *outfitVisualAnalysis,
) error {

	_, err := tx.Exec(`
		INSERT INTO outfit_visual_analysis (
			photo_id,
			description_id,
			silhouette_relationship,
			color_relationship,
			texture_relationship,
			volume_relationship,
			layer_relationship
		)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`,
		photoID,
		descriptionID,
		data.SilhouetteRelationship,
		data.ColorRelationship,
		data.TextureRelationship,
		data.VolumeRelationship,
		data.LayerRelationship,
	)

	return err
}

// ============================================================
// OUTFIT LANGUAGE
// ============================================================

func indexOutfitLanguage(
	tx *sql.Tx,
	photoID int64,
	descriptionID int64,
	data *outfitVisualLanguage,
) error {

	_, err := tx.Exec(`
		INSERT INTO outfit_visual_language (
			photo_id,
			description_id,
			style_identity,
			silhouette_logic,
			attention_flow,
			balance_analysis
		)
		VALUES (?, ?, ?, ?, ?, ?)
	`,
		photoID,
		descriptionID,
		data.StyleIdentity,
		data.SilhouetteLogic,
		data.AttentionFlow,
		data.BalanceAnalysis,
	)

	return err
}