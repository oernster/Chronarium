package layout

import "image"

// namedPlaces is where a drawing goes in its frame and where the names of its parts go, from the
// frame's left top corner.
type namedPlaces struct {
	art  image.Rectangle
	way  Tag
	tags []Tag
}

// tagged are those of each mechanism, landscape first. They were looked for so that no name lies
// over a part at any of the stages; tests/fit holds the names to standing apart.
var tagged = map[string][2]namedPlaces{
	"verge_and_foliot": {
		{art: image.Rect(40, 190, 1000, 950), way: Tag{image.Pt(136, 976), false}, tags: []Tag{{image.Pt(371, 148), false}, {image.Pt(580, 420), true}, {image.Pt(660, 324), true}, {image.Pt(51, 276), false}, {image.Pt(860, 1012), true}, {image.Pt(860, 164), true}}},
		{art: image.Rect(40, 20, 960, 670), way: Tag{image.Pt(328, 700), true}, tags: []Tag{{image.Pt(580, 148), true}, {image.Pt(451, 244), false}, {image.Pt(1100, 100), true}, {image.Pt(580, 756), true}, {image.Pt(771, 756), false}, {image.Pt(1100, 180), true}}},
	},
	"anchor_escapement": {
		{art: image.Rect(0, 14, 1040, 1034), way: Tag{image.Pt(1016, 989), true}, tags: []Tag{{image.Pt(51, 1000), false}, {image.Pt(51, 52), false}, {image.Pt(989, 52), true}, {image.Pt(51, 134), false}, {image.Pt(989, 134), true}}},
		{art: image.Rect(250, 14, 843, 782), way: Tag{image.Pt(777, 735), false}, tags: []Tag{{image.Pt(51, 764), false}, {image.Pt(51, 52), false}, {image.Pt(800, 52), false}, {image.Pt(51, 134), false}, {image.Pt(900, 134), false}}},
	},
	"deadbeat_escapement": {
		{art: image.Rect(0, 14, 1040, 985), way: Tag{image.Pt(728, 952), false}, tags: []Tag{{image.Pt(340, 996), true}, {image.Pt(51, 84), false}, {image.Pt(989, 116), true}, {image.Pt(51, 196), false}, {image.Pt(989, 196), true}}},
		{art: image.Rect(230, 14, 850, 782), way: Tag{image.Pt(1384, 748), true}, tags: []Tag{{image.Pt(1060, 756), true}, {image.Pt(211, 68), false}, {image.Pt(940, 68), true}, {image.Pt(91, 164), false}, {image.Pt(891, 196), false}}},
	},
	"detent_escapement": {
		{art: image.Rect(10, 30, 1030, 1034), way: Tag{image.Pt(568, 892), false}, tags: []Tag{{image.Pt(171, 1012), false}, {image.Pt(940, 388), true}, {image.Pt(989, 676), true}, {image.Pt(989, 484), true}, {image.Pt(611, 228), false}, {image.Pt(451, 68), false}, {image.Pt(820, 308), true}, {image.Pt(820, 148), true}}},
		{art: image.Rect(60, 14, 850, 782), way: Tag{image.Pt(376, 760), false}, tags: []Tag{{image.Pt(1180, 756), true}, {image.Pt(980, 308), true}, {image.Pt(900, 548), true}, {image.Pt(651, 452), false}, {image.Pt(1340, 164), true}, {image.Pt(740, 52), true}, {image.Pt(860, 228), true}, {image.Pt(820, 132), true}}},
	},
	"lever_escapement": {
		{art: image.Rect(0, 14, 1040, 1034), way: Tag{image.Pt(712, 964), false}, tags: []Tag{{image.Pt(340, 1012), true}, {image.Pt(211, 452), false}, {image.Pt(989, 564), true}, {image.Pt(651, 372), false}, {image.Pt(989, 276), true}, {image.Pt(51, 196), false}, {image.Pt(51, 292), false}, {image.Pt(171, 52), false}, {image.Pt(989, 52), true}}},
		{art: image.Rect(310, 14, 710, 782), way: Tag{image.Pt(1000, 688), true}, tags: []Tag{{image.Pt(51, 756), false}, {image.Pt(51, 516), false}, {image.Pt(691, 372), false}, {image.Pt(651, 292), false}, {image.Pt(900, 148), true}, {image.Pt(51, 260), false}, {image.Pt(51, 356), false}, {image.Pt(380, 52), true}, {image.Pt(51, 180), false}}},
	},
	"gear_train": {
		{art: image.Rect(140, 150, 900, 900), tags: []Tag{{image.Pt(51, 932), false}, {image.Pt(989, 84), true}, {image.Pt(51, 532), false}}},
		{art: image.Rect(300, 60, 1200, 740), tags: []Tag{{image.Pt(51, 644), false}, {image.Pt(1449, 116), true}, {image.Pt(1220, 196), true}}},
	},
	"going_train": {
		{art: image.Rect(0, 20, 1040, 1010), tags: []Tag{{image.Pt(340, 996), true}, {image.Pt(611, 212), false}, {image.Pt(989, 292), true}, {image.Pt(51, 100), false}, {image.Pt(51, 516), false}, {image.Pt(989, 132), true}, {image.Pt(900, 52), true}}},
		{art: image.Rect(400, 14, 1100, 782), tags: []Tag{{image.Pt(251, 740), false}, {image.Pt(1260, 356), true}, {image.Pt(971, 260), false}, {image.Pt(540, 372), true}, {image.Pt(460, 164), true}, {image.Pt(1140, 164), true}, {image.Pt(851, 52), false}}},
	},
	"motion_work": {
		{art: image.Rect(110, 100, 1040, 930), tags: []Tag{{image.Pt(989, 980), true}, {image.Pt(51, 164), false}, {image.Pt(620, 68), true}, {image.Pt(51, 884), false}, {image.Pt(989, 132), true}, {image.Pt(51, 452), false}}},
		{art: image.Rect(350, 30, 1150, 770), tags: []Tag{{image.Pt(1300, 708), true}, {image.Pt(211, 164), false}, {image.Pt(1449, 116), true}, {image.Pt(251, 724), false}, {image.Pt(1449, 484), true}, {image.Pt(51, 548), false}}},
	},
	"mainspring_and_barrel": {
		{art: image.Rect(40, 200, 1000, 980), tags: []Tag{{image.Pt(299, 891), true}, {image.Pt(987, 443), true}, {image.Pt(907, 315), true}}},
		{art: image.Rect(340, 90, 1160, 760), tags: []Tag{{image.Pt(187, 443), false}, {image.Pt(1195, 411), true}, {image.Pt(1147, 235), true}}},
	},
	"fusee": {
		{art: image.Rect(40, 200, 1000, 980), tags: []Tag{{image.Pt(459, 891), true}, {image.Pt(523, 331), true}, {image.Pt(939, 891), true}}},
		{art: image.Rect(340, 90, 1160, 760), tags: []Tag{{image.Pt(299, 683), false}, {image.Pt(587, 187), false}, {image.Pt(1227, 427), true}}},
	},
	"remontoire": {
		{art: image.Rect(40, 200, 1000, 980), tags: []Tag{{image.Pt(315, 891), true}, {image.Pt(427, 891), false}, {image.Pt(843, 443), false}, {image.Pt(235, 411), false}}},
		{art: image.Rect(340, 90, 1160, 760), tags: []Tag{{image.Pt(571, 683), true}, {image.Pt(987, 683), true}, {image.Pt(1307, 379), true}, {image.Pt(507, 267), true}}},
	},
	"coaxial_escapement": {
		{art: image.Rect(40, 200, 1000, 980), tags: []Tag{{image.Pt(731, 891), true}, {image.Pt(91, 795), false}, {image.Pt(59, 235), false}, {image.Pt(411, 235), false}, {image.Pt(811, 315), true}}},
		{art: image.Rect(340, 90, 1160, 760), tags: []Tag{{image.Pt(955, 683), true}, {image.Pt(347, 603), false}, {image.Pt(43, 331), false}, {image.Pt(683, 155), false}, {image.Pt(1339, 203), true}}},
	},
	"sundial": {
		{art: image.Rect(40, 200, 1000, 980), tags: []Tag{{image.Pt(747, 251), true}, {image.Pt(987, 331), true}, {image.Pt(459, 251), true}}},
		{art: image.Rect(340, 90, 1160, 760), tags: []Tag{{image.Pt(747, 139), false}, {image.Pt(1307, 379), true}, {image.Pt(171, 155), false}}},
	},
	"water_clock_constant_level": {
		{art: image.Rect(40, 200, 1000, 980), tags: []Tag{{image.Pt(139, 555), false}, {image.Pt(539, 731), true}, {image.Pt(859, 971), true}, {image.Pt(827, 571), true}}},
		{art: image.Rect(340, 90, 1160, 760), tags: []Tag{{image.Pt(219, 395), false}, {image.Pt(763, 539), true}, {image.Pt(1035, 747), false}, {image.Pt(1307, 539), true}}},
	},
	"balance_and_spring": {
		{art: image.Rect(40, 200, 1000, 980), tags: []Tag{{image.Pt(347, 267), true}, {image.Pt(683, 267), false}, {image.Pt(43, 891), false}, {image.Pt(59, 587), false}}},
		{art: image.Rect(340, 90, 1160, 760), tags: []Tag{{image.Pt(203, 219), false}, {image.Pt(1371, 427), true}, {image.Pt(1323, 347), true}, {image.Pt(331, 427), false}}},
	},
	"tuning_fork": {
		{art: image.Rect(40, 200, 1000, 980), tags: []Tag{{image.Pt(107, 539), false}, {image.Pt(171, 235), false}, {image.Pt(731, 571), false}, {image.Pt(875, 923), true}}},
		{art: image.Rect(340, 90, 1160, 760), tags: []Tag{{image.Pt(347, 395), false}, {image.Pt(139, 171), false}, {image.Pt(923, 395), false}, {image.Pt(1419, 603), true}}},
	},
	"caesium_beam": {
		{art: image.Rect(40, 200, 1000, 980), tags: []Tag{{image.Pt(155, 587), true}, {image.Pt(667, 347), true}, {image.Pt(539, 459), true}, {image.Pt(411, 843), true}, {image.Pt(955, 315), true}}},
		{art: image.Rect(340, 90, 1160, 760), tags: []Tag{{image.Pt(187, 539), false}, {image.Pt(395, 203), false}, {image.Pt(283, 315), false}, {image.Pt(667, 651), true}, {image.Pt(1387, 283), true}}},
	},
	"caesium_fountain": {
		{art: image.Rect(40, 200, 1000, 980), tags: []Tag{{image.Pt(411, 251), true}, {image.Pt(635, 251), false}, {image.Pt(123, 939), false}, {image.Pt(747, 923), false}, {image.Pt(763, 539), false}}},
		{art: image.Rect(340, 90, 1160, 760), tags: []Tag{{image.Pt(187, 235), false}, {image.Pt(1323, 363), true}, {image.Pt(1131, 731), true}, {image.Pt(1243, 571), true}, {image.Pt(1227, 443), true}}},
	},
	"optical_lattice": {
		{art: image.Rect(40, 200, 1000, 980), tags: []Tag{{image.Pt(443, 331), true}, {image.Pt(363, 555), false}, {image.Pt(619, 827), false}}},
		{art: image.Rect(340, 90, 1160, 760), tags: []Tag{{image.Pt(443, 235), true}, {image.Pt(619, 379), false}, {image.Pt(1227, 603), true}}},
	},
	"compensated_pendulum": {
		{art: image.Rect(40, 200, 1000, 980), tags: []Tag{{image.Pt(43, 539), false}, {image.Pt(795, 539), false}, {image.Pt(283, 811), false}}},
		{art: image.Rect(340, 90, 1160, 760), tags: []Tag{{image.Pt(315, 379), false}, {image.Pt(1195, 379), true}, {image.Pt(971, 619), true}}},
	},
	"bimetal_balance": {
		{art: image.Rect(40, 200, 1000, 980), tags: []Tag{{image.Pt(43, 699), false}, {image.Pt(987, 475), true}, {image.Pt(843, 843), false}, {image.Pt(795, 923), true}}},
		{art: image.Rect(340, 90, 1160, 760), tags: []Tag{{image.Pt(283, 443), false}, {image.Pt(1179, 379), true}, {image.Pt(1243, 491), true}, {image.Pt(1035, 699), true}}},
	},
	"tourbillon": {
		{art: image.Rect(40, 200, 1000, 980), tags: []Tag{{image.Pt(779, 971), true}, {image.Pt(347, 939), true}, {image.Pt(43, 331), false}, {image.Pt(683, 171), false}, {image.Pt(715, 251), false}, {image.Pt(91, 235), false}}},
		{art: image.Rect(340, 90, 1160, 760), tags: []Tag{{image.Pt(299, 715), false}, {image.Pt(171, 619), false}, {image.Pt(267, 267), false}, {image.Pt(1291, 187), true}, {image.Pt(1339, 283), true}, {image.Pt(139, 411), false}}},
	},
	"striking": {
		{art: image.Rect(40, 200, 1000, 980), tags: []Tag{{image.Pt(107, 459), false}, {image.Pt(523, 379), true}, {image.Pt(587, 283), false}}},
		{art: image.Rect(340, 90, 1160, 760), tags: []Tag{{image.Pt(43, 491), false}, {image.Pt(731, 267), true}, {image.Pt(971, 155), false}}},
	},
	"quartz_divider": {
		{art: image.Rect(30, 200, 690, 980), tags: []Tag{{image.Pt(459, 379), true}, {image.Pt(907, 523), true}, {image.Pt(123, 843), false}, {image.Pt(859, 651), true}, {image.Pt(987, 795), true}}},
		{art: image.Rect(240, 90, 1060, 760), tags: []Tag{{image.Pt(171, 187), false}, {image.Pt(1275, 331), true}, {image.Pt(187, 603), false}, {image.Pt(1227, 507), true}, {image.Pt(1355, 683), true}}},
	},
}
