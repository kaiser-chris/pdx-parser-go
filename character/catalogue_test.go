package character

import (
	"slices"
	"testing"
)

// alike are the genes of Europa Universalis 5 and Crusader Kings 3 that are
// Victoria 3's under another key, by their key, which share its name: a game
// has only one of them, so the panel never shows both.
var alike = map[string]string{
	"gene_eye_spacing":         "gene_eye_distance",
	"gene_eye_open":            "gene_eye_shut",
	"gene_mouth_lower_lip_pad": "gene_mouth_lower_lip_pads",
	"poses_height":             "gene_height",
	"gene_aging_eyes":          "gene_old_eyes",
	"gene_aging_forehead":      "gene_old_forehead",
	"gene_aging_mouth":         "gene_old_mouth",
	"hair_styles":              "hairstyles",
	"eyes":                     "eye_accessory",
	"eyelashes":                "eye_lashes_accessory",
	"mouth_inside":             "teeth_accessory",

	// Crusader Kings 3's.
	"face_detail_temple_def":             "gene_temple_def",
	"gene_bs_forehead_brow_width":        "gene_forehead_brow_width",
	"gene_bs_forehead_brow_forward":      "gene_forehead_brow_forward",
	"gene_bs_forehead_brow_curve":        "gene_forehead_brow_curve",
	"gene_bs_forehead_brow_inner_height": "gene_forehead_brow_inner_height",
	"gene_bs_forehead_brow_outer_height": "gene_forehead_brow_outer_height",
	"gene_bs_eye_size":                   "gene_eye_size",
	"face_detail_eye_socket":             "gene_eye_socket",
	"gene_bs_eye_upper_lid_size":         "gene_eye_upper_lid_size",
	"face_detail_eye_lower_lid_def":      "gene_eye_lower_lid_def",
	"gene_bs_eye_fold_shape":             "gene_eye_fold_shape",
	"eyelashes_accessory":                "eye_lashes_accessory",
	"gene_bs_nose_size":                  "gene_nose_size",
	"gene_bs_nose_length":                "gene_nose_length",
	"gene_bs_nose_height":                "gene_nose_height",
	"gene_bs_nose_forward":               "gene_nose_forward",
	"gene_bs_nose_ridge_angle":           "gene_nose_ridge_angle",
	"gene_bs_nose_ridge_width":           "gene_nose_ridge_width",
	"face_detail_nose_ridge_def":         "gene_nose_ridge_def",
	"gene_bs_nose_tip_width":             "gene_nose_tip_width",
	"gene_bs_nose_tip_angle":             "gene_nose_tip_angle",
	"gene_bs_nose_tip_forward":           "gene_nose_tip_forward",
	"face_detail_nose_tip_def":           "gene_nose_tip_def",
	"gene_bs_nose_nostril_width":         "gene_nose_nostril_width",
	"gene_bs_nose_nostril_height":        "gene_nose_nostril_height",
	"gene_bs_cheek_height":               "gene_cheek_height",
	"gene_bs_cheek_width":                "gene_cheek_width",
	"gene_bs_cheek_forward":              "gene_cheek_forward",
	"face_detail_cheek_fat":              "gene_cheek_fat",
	"face_detail_cheek_def":              "gene_cheek_def",
	"gene_bs_mouth_upper_lip_full":       "gene_mouth_upper_lip_full",
	"gene_bs_mouth_upper_lip_width":      "gene_mouth_upper_lip_width",
	"gene_bs_mouth_upper_lip_def":        "gene_mouth_upper_lip_def",
	"gene_bs_mouth_lower_lip_full":       "gene_mouth_lower_lip_full",
	"gene_bs_mouth_lower_lip_width":      "gene_mouth_lower_lip_width",
	"gene_bs_mouth_lower_lip_def":        "gene_mouth_lower_lip_def",
	"gene_bs_mouth_lower_lip_pad":        "gene_mouth_lower_lip_pad",
	"gene_bs_mouth_philtrum_width":       "gene_mouth_philtrum_width",
	"gene_bs_mouth_philtrum_def":         "gene_mouth_philtrum_def",
	"gene_bs_mouth_philtrum_shape":       "gene_mouth_philtrum_shape",
	"gene_bs_jaw_def":                    "gene_jaw_def",
	"face_detail_chin_def":               "gene_chin_def",
	"gene_bs_ear_size":                   "gene_ear_size",
	"gene_bs_ear_angle":                  "gene_ear_angle",
	"gene_bs_ear_outward":                "gene_ear_out",
	"gene_bs_ear_inner_shape":            "gene_ear_inner_shape",
	"complexion":                         "gene_complexion",
}

// Every gene the catalogue knows is in one category, under a name of its
// own there but for the genes alike, and Other and Colours are where the
// panel expects them.
func TestCatalogue(t *testing.T) {
	seen := map[string]string{}

	for _, category := range categories {
		names := map[string]string{}

		for _, gene := range category.Genes {
			if other, ok := seen[gene.Key]; ok {
				t.Errorf("%s is in %s and %s", gene.Key, other, category.ID)
			}

			if other, ok := names[gene.Name]; ok && alike[gene.Key] != other && alike[other] != gene.Key {
				t.Errorf("%s is named %q twice", category.ID, gene.Name)
			}

			seen[gene.Key], names[gene.Name] = category.ID, gene.Key
		}
	}

	if category, name := Place("gene_nose_size"); categories[category].ID != "nose" || name != "Nose Size" {
		t.Errorf("gene_nose_size is %s %q", categories[category].ID, name)
	}

	// A gene the catalogue does not know, such as a mod's, is Other, by its
	// key.
	if category, name := Place("gene_mod_freckles"); categories[category].ID != CategoryOther || name != "gene_mod_freckles" {
		t.Errorf("gene_mod_freckles is %s %q", categories[category].ID, name)
	}
}

// The keys of the game's files are shown as words.
func TestFriendly(t *testing.T) {
	for key, want := range map[string]string{
		"european_hairstyles":   "European Hairstyles",
		"male_hair_european_01": "Male Hair European 01",
		"abraham_lincoln":       "Abraham Lincoln",
		"":                      "",
		"__odd__key":            "Odd Key",
	} {
		if got := Friendly(key); got != want {
			t.Errorf("Friendly(%q) = %q, want %q", key, got, want)
		}
	}
}

// The catalogue orders genes by category, then as it lists them, and those
// it does not know after those it does, as they come.
func TestOrder(t *testing.T) {
	keys := []string{"gene_mod_b", "gene_chin_width", "gene_mod_a", "gene_nose_width", "gene_nose_size", "skin_color"}
	slices.SortStableFunc(keys, Order)

	if want := []string{"gene_nose_size", "gene_nose_width", "gene_chin_width", "skin_color", "gene_mod_b", "gene_mod_a"}; !slices.Equal(keys, want) {
		t.Errorf("ordered %v, want %v", keys, want)
	}
}

// Categories is a copy, which changing does not change the catalogue.
func TestCategoriesCopied(t *testing.T) {
	copied := Categories()
	copied[0].Name = "changed"

	if categories[0].Name == "changed" {
		t.Error("changing Categories changed the catalogue")
	}
}
