package character

import (
	"slices"
	"strings"
	"unicode"
)

// The catalogue sorts the genes into categories a person editing a face
// looks for, and gives each a name. The game files name a gene only by its
// key, such as gene_forehead_brow_inner_height, and group them by nothing
// such a person would look for, so both are kept here, for the genes of
// Victoria 3, Europa Universalis 5 and Crusader Kings 3, which share many
// keys and name some of the same things differently, such as
// gene_eye_distance and gene_eye_spacing, or Crusader Kings 3's
// gene_bs_nose_size for gene_nose_size. The names of Crusader Kings 3's genes
// follow those its ruler designer shows, worded as the others are here, and
// the categories the group of each gene, split finer. A gene the catalogue
// does not know, such as one a mod adds, is in Other under its key.

// Category is one group of genes.
type Category struct {
	// ID is what tells the category apart, and Name what it is called.
	ID, Name string

	// Genes are the genes in it, in the order they are listed. Colours lists
	// the colour genes, and Other none: it holds what no category does.
	Genes []Catalogued
}

// Catalogued is a gene the catalogue knows: its key and its name.
type Catalogued struct {
	Key, Name string
}

// The categories that are not lists of morph genes: the colours of the skin,
// the hair and the eyes, and the genes the catalogue does not know.
const (
	CategoryColours = "colours"
	CategoryOther   = "other"
)

// categories are the categories, in the order they are listed.
var categories = []Category{
	{ID: "head", Name: "Head", Genes: []Catalogued{
		{"gene_head_height", "Head Height"},
		{"gene_head_width", "Head Width"},
		{"gene_head_size", "Head Size"},
		{"gene_head_profile", "Profile"},
		{"gene_head_top_height", "Crown Height"},
		{"gene_head_top_width", "Crown Width"},
		{"gene_asian_east", "East Asian Features"},
		{"gene_head_face_forward", "Face Projection"},
		{"gene_skull_height", "Skull Height"},
		{"gene_skull_width", "Skull Width"},
		{"gene_skull_depth", "Skull Depth"},
		{"gene_temple_def", "Temple Definition"},
		{"face_detail_temple_def", "Temple Definition"},
	}},
	{ID: "forehead", Name: "Forehead & Brows", Genes: []Catalogued{
		{"gene_forehead_height", "Forehead Height"},
		{"gene_forehead_width", "Forehead Width"},
		{"gene_forehead_angle", "Forehead Slope"},
		{"gene_forehead_roundness", "Forehead Roundness"},
		{"gene_forehead_brow_height", "Brow Height"},
		{"gene_forehead_brow_width", "Brow Width"},
		{"gene_bs_forehead_brow_width", "Brow Width"},
		{"gene_forehead_brow_forward", "Brow Ridge"},
		{"gene_bs_forehead_brow_forward", "Brow Ridge"},
		{"gene_forehead_brow_curve", "Brow Arch"},
		{"gene_bs_forehead_brow_curve", "Brow Arch"},
		{"gene_forehead_brow_inner_height", "Inner Brow Height"},
		{"gene_bs_forehead_brow_inner_height", "Inner Brow Height"},
		{"gene_forehead_brow_outer_height", "Outer Brow Height"},
		{"gene_bs_forehead_brow_outer_height", "Outer Brow Height"},
		{"gene_forehead_brow_angle", "Brow Angle"},
		{"gene_eyebrows_shape", "Eyebrow Shape"},
		{"gene_eyebrows_fullness", "Eyebrow Thickness"},
		{"gene_eyebrows_inner", "Inner Eyebrows"},
		{"gene_eyebrows_outer", "Outer Eyebrows"},
		{"expressions_brow", "Brow Expression"},
		{"expressions_forehead", "Forehead Expression"},
	}},
	{ID: "eyes", Name: "Eyes", Genes: []Catalogued{
		{"eye_accessory", "Eye Type"},
		{"eyes", "Eye Type"},
		{"gene_eye_size", "Eye Size"},
		{"gene_bs_eye_size", "Eye Size"},
		{"gene_eye_distance", "Eye Spacing"},
		{"gene_eye_spacing", "Eye Spacing"},
		{"gene_eye_height", "Eye Height"},
		{"gene_eye_angle", "Eye Tilt"},
		{"gene_eye_depth", "Eye Depth"},
		{"gene_eye_forward", "Eye Projection"},
		{"gene_eye_socket", "Eye Socket"},
		{"face_detail_eye_socket", "Eye Socket"},
		{"gene_eye_shut", "Openness"},
		{"gene_eye_open", "Openness"},
		{"gene_eye_upper_lid_size", "Upper Lid Size"},
		{"gene_bs_eye_upper_lid_size", "Upper Lid Size"},
		{"gene_eye_upper_lid_shape", "Upper Lid Shape"},
		{"gene_eye_lower_lid_def", "Lower Lid Definition"},
		{"face_detail_eye_lower_lid_def", "Lower Lid Definition"},
		{"gene_eye_fold_shape", "Lid Fold"},
		{"gene_bs_eye_fold_shape", "Lid Fold"},
		{"gene_eye_fold_droop", "Lid Droop"},
		{"gene_eye_corner_def", "Corner Definition"},
		{"gene_eye_corner_depth_min", "Inner Corner Depth"},
		{"gene_bs_eye_corner_depth", "Corner Depth"},
		{"eyelashes", "Eyelashes"},
		{"eye_lashes_accessory", "Eyelashes"},
		{"eyelashes_accessory", "Eyelashes"},
		{"gene_eyelashes", "Eyeliner"},
		{"expressions_eyes", "Eye Expression"},
	}},
	{ID: "nose", Name: "Nose", Genes: []Catalogued{
		{"gene_nose_size", "Nose Size"},
		{"gene_bs_nose_size", "Nose Size"},
		{"gene_nose_width", "Nose Width"},
		{"gene_nose_length", "Length"},
		{"gene_bs_nose_length", "Length"},
		{"gene_nose_height", "Height"},
		{"gene_bs_nose_height", "Height"},
		{"gene_nose_forward", "Projection"},
		{"gene_bs_nose_forward", "Projection"},
		{"gene_bs_nose_profile", "Profile"},
		{"gene_nose_curve", "Bridge Curve"},
		{"gene_nose_hawk", "Hooked Bridge"},
		{"gene_nose_ridge_angle", "Bridge Angle"},
		{"gene_bs_nose_ridge_angle", "Bridge Angle"},
		{"gene_nose_ridge_shape", "Bridge Shape"},
		{"gene_nose_ridge_width", "Bridge Width"},
		{"gene_bs_nose_ridge_width", "Bridge Width"},
		{"gene_nose_ridge_def", "Bridge Definition"},
		{"face_detail_nose_ridge_def", "Bridge Definition"},
		{"gene_nose_ridge_def_min", "Bridge Softness"},
		{"gene_nose_root_def", "Root Definition"},
		{"gene_nose_tip_size", "Tip Size"},
		{"gene_nose_tip_width", "Tip Width"},
		{"gene_bs_nose_tip_width", "Tip Width"},
		{"gene_nose_tip_angle", "Tip Angle"},
		{"gene_bs_nose_tip_angle", "Tip Angle"},
		{"gene_nose_tip_forward", "Tip Projection"},
		{"gene_bs_nose_tip_forward", "Tip Projection"},
		{"gene_nose_tip_def", "Tip Definition"},
		{"face_detail_nose_tip_def", "Tip Definition"},
		{"gene_nose_nostril_width", "Nostril Width"},
		{"gene_bs_nose_nostril_width", "Nostril Width"},
		{"gene_nose_nostril_height", "Nostril Height"},
		{"gene_bs_nose_nostril_height", "Nostril Height"},
		{"gene_nose_nostril_angle", "Nostril Flare"},
		{"face_detail_nasolabial", "Nasolabial Folds"},
	}},
	{ID: "cheeks", Name: "Cheeks", Genes: []Catalogued{
		{"gene_cheek_prom", "Cheekbones"},
		{"gene_cheek_height", "Cheek Height"},
		{"gene_bs_cheek_height", "Cheek Height"},
		{"gene_cheek_width", "Cheek Width"},
		{"gene_bs_cheek_width", "Cheek Width"},
		{"gene_cheek_forward", "Cheek Projection"},
		{"gene_bs_cheek_forward", "Cheek Projection"},
		{"gene_cheek_fat", "Cheek Fullness"},
		{"face_detail_cheek_fat", "Cheek Fullness"},
		{"gene_cheek_def", "Cheek Definition"},
		{"face_detail_cheek_def", "Cheek Definition"},
	}},
	{ID: "mouth", Name: "Mouth", Genes: []Catalogued{
		{"teeth_accessory", "Teeth"},
		{"mouth_inside", "Teeth"},
		{"gene_mouth_width", "Mouth Width"},
		{"gene_mouth_height", "Mouth Height"},
		{"gene_mouth_forward", "Projection"},
		{"gene_mouth_corner_height", "Corner Height"},
		{"gene_mouth_corner_depth", "Corner Depth"},
		{"gene_mouth_open", "Lips Parted"},
		{"gene_mouth_upper_lip_size", "Upper Lip Size"},
		{"gene_mouth_upper_lip_full", "Upper Lip Fullness"},
		{"gene_bs_mouth_upper_lip_full", "Upper Lip Fullness"},
		{"gene_mouth_upper_lip_width", "Upper Lip Width"},
		{"gene_bs_mouth_upper_lip_width", "Upper Lip Width"},
		{"gene_bs_mouth_upper_lip_profile", "Upper Lip Profile"},
		{"gene_mouth_upper_lip_curve", "Cupid's Bow"},
		{"gene_mouth_upper_lip_shape", "Upper Lip Shape"},
		{"gene_mouth_upper_lip_def", "Upper Lip Definition"},
		{"gene_bs_mouth_upper_lip_def", "Upper Lip Definition"},
		{"gene_mouth_lower_lip_size", "Lower Lip Size"},
		{"gene_mouth_lower_lip_full", "Lower Lip Fullness"},
		{"gene_bs_mouth_lower_lip_full", "Lower Lip Fullness"},
		{"gene_mouth_lower_lip_width", "Lower Lip Width"},
		{"gene_bs_mouth_lower_lip_width", "Lower Lip Width"},
		{"gene_mouth_lower_lip_def", "Lower Lip Definition"},
		{"gene_bs_mouth_lower_lip_def", "Lower Lip Definition"},
		{"gene_mouth_lower_lip_pads", "Lower Lip Pads"},
		{"gene_mouth_lower_lip_pad", "Lower Lip Pads"},
		{"gene_bs_mouth_lower_lip_pad", "Lower Lip Pads"},
		{"gene_mouth_lip_def", "Lip Definition"},
		{"gene_mouth_philtrum_width", "Philtrum Width"},
		{"gene_bs_mouth_philtrum_width", "Philtrum Width"},
		{"gene_mouth_philtrum_def", "Philtrum Depth"},
		{"gene_bs_mouth_philtrum_def", "Philtrum Depth"},
		{"gene_mouth_philtrum_curve", "Philtrum Curve"},
		{"gene_mouth_philtrum_shape", "Philtrum Shape"},
		{"gene_bs_mouth_philtrum_shape", "Philtrum Shape"},
		{"gene_lip_color", "Lip Colour"},
		{"expressions_mouth", "Mouth Expression"},
	}},
	{ID: "jaw", Name: "Jaw & Chin", Genes: []Catalogued{
		{"gene_jaw_width", "Jaw Width"},
		{"gene_jaw_height", "Jaw Height"},
		{"gene_jaw_angle", "Jaw Angle"},
		{"gene_jaw_forward", "Jaw Projection"},
		{"gene_jaw_def", "Jaw Definition"},
		{"gene_bs_jaw_def", "Jaw Definition"},
		{"gene_chin_width", "Chin Width"},
		{"gene_chin_height", "Chin Height"},
		{"gene_chin_forward", "Chin Projection"},
		{"gene_chin_size", "Chin Size"},
		{"gene_chin_length", "Chin Length"},
		{"gene_chin_def", "Chin Definition"},
		{"face_detail_chin_def", "Chin Definition"},
		{"gene_chin_dimple", "Chin Dimple"},
		{"face_detail_chin_cleft", "Chin Cleft"},
	}},
	{ID: "ears", Name: "Ears", Genes: []Catalogued{
		{"gene_ear_size", "Ear Size"},
		{"gene_bs_ear_size", "Ear Size"},
		{"gene_ear_angle", "Ear Angle"},
		{"gene_bs_ear_angle", "Ear Angle"},
		{"gene_ear_out", "Protrusion"},
		{"gene_bs_ear_outward", "Protrusion"},
		{"gene_ear_upper_bend", "Upper Fold"},
		{"gene_ear_lower_bend", "Lobe Fold"},
		{"gene_bs_ear_bend", "Ear Fold"},
		{"gene_ear_inner_shape", "Inner Shape"},
		{"gene_bs_ear_inner_shape", "Inner Shape"},
	}},
	{ID: "body", Name: "Neck & Body", Genes: []Catalogued{
		{"gene_neck_length", "Neck Length"},
		{"gene_neck_width", "Neck Width"},
		{"gene_neck_def", "Neck Definition"},
		{"gene_bs_body_type", "Build"},
		{"gene_bs_body_shape", "Muscles"},
		{"gene_bs_bust", "Bust"},
		{"gene_height", "Height"},
		{"poses_height", "Height"},
		{"gene_body_weight", "Weight"},
	}},
	{ID: "ageing", Name: "Ageing & Skin", Genes: []Catalogued{
		{"gene_age", "Apparent Age"},
		{"gene_old_eyes", "Aged Eyes"},
		{"gene_old_forehead", "Aged Forehead"},
		{"gene_old_nose", "Aged Nose"},
		{"gene_old_mouth", "Aged Mouth"},
		{"gene_old_ears", "Aged Ears"},
		{"gene_aging_body", "Aged Body"},
		{"gene_aging_eyes", "Aged Eyes"},
		{"gene_aging_forehead", "Aged Forehead"},
		{"gene_aging_mouth", "Aged Mouth"},
		{"gene_aging_colors", "Ageing Colours"},
		{"gene_crowfeet", "Crow's Feet"},
		{"gene_frown", "Frown Lines"},
		{"gene_surprise", "Forehead Lines"},
		{"expression_brow_wrinkles", "Brow Furrows"},
		{"expression_eye_wrinkles", "Eye Wrinkles"},
		{"expression_forehead_wrinkles", "Forehead Wrinkles"},
		{"expression_other", "Cheek & Nose Wrinkles"},
		{"gene_complexion", "Complexion"},
		// Crusader Kings 3's complexion picks the textures of the skin as
		// well as the colour of the lips, though its ruler designer names it
		// Lip Color after the lips alone.
		{"complexion", "Complexion"},
		{"gene_skin_detail", "Skin Detail"},
		{"gene_skin_noise", "Skin Noise"},
		{"gene_blush", "Blush"},
		{"gene_eye_socket_color", "Eye Socket Colour"},
		{"gene_stubble", "Stubble"},
		{"gene_face_dacals", "Face Marks"},
	}},
	{ID: "hair", Name: "Hair & Beard", Genes: []Catalogued{
		{"hairstyles", "Hairstyle"},
		{"hair_styles", "Hairstyle"},
		{"beards", "Beard"},
		{"mustaches", "Moustache"},
		{"gene_hair_type", "Hair Type"},
		{"gene_baldness", "Baldness"},
		{"gene_body_hair", "Body Hair"},
	}},
	{ID: "props", Name: "Props", Genes: []Catalogued{
		{"props", "Prop"},
	}},
	{ID: CategoryColours, Name: "Colours", Genes: []Catalogued{
		{"skin_color", "Skin"},
		{"hair_color", "Hair"},
		{"eye_color", "Eyes"},
	}},
	{ID: CategoryOther, Name: "Other"},
}

// places finds the category and the name of every gene the catalogue knows,
// by its key.
var places = func() map[string]place {
	index := map[string]place{}

	for position, category := range categories {
		for at, gene := range category.Genes {
			index[gene.Key] = place{category: position, at: at, name: gene.Name}
		}
	}

	return index
}()

// place is where the catalogue puts a gene: the position of its category,
// its own among the genes of the category, and its name.
type place struct {
	category, at int
	name         string
}

// Categories are the categories, in the order they are listed. The genes of
// each are the catalogue's own and must not be changed.
func Categories() []Category {
	return slices.Clone(categories)
}

// Place is the category a gene is in, by its position among Categories, and
// the name it is called by: what the catalogue says, or Other and the gene's
// own key.
func Place(key string) (category int, name string) {
	if found, ok := places[key]; ok {
		return found.category, found.name
	}

	return OtherCategory(), key
}

// Order compares two genes by where the catalogue lists them: by category,
// and within one in the catalogue's order, a gene it knows before one it does
// not. Genes it does not know compare equal, so that a stable sort keeps them
// in the order of the files.
func Order(first, second string) int {
	a, known := places[first]
	b, alsoKnown := places[second]

	if !known {
		a.category = OtherCategory()
	}

	if !alsoKnown {
		b.category = OtherCategory()
	}

	switch {
	case a.category != b.category:
		return a.category - b.category
	case known && alsoKnown:
		return a.at - b.at
	case known:
		return -1
	case alsoKnown:
		return 1
	}

	return 0
}

// OtherCategory is the position of Other among the categories.
func OtherCategory() int {
	for position, category := range categories {
		if category.ID == CategoryOther {
			return position
		}
	}

	return len(categories) - 1
}

// Friendly turns a key of the game's files into words to show:
// european_hairstyles becomes European Hairstyles. The games' keys are lower
// case words joined by underscores, which says enough of them to read.
func Friendly(key string) string {
	words := strings.FieldsFunc(key, func(r rune) bool { return r == '_' || r == ' ' })

	for index, word := range words {
		runes := []rune(word)
		runes[0] = unicode.ToUpper(runes[0])
		words[index] = string(runes)
	}

	return strings.Join(words, " ")
}
