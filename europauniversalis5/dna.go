package europauniversalis5

// DNAStringValueSize is how many bytes Europa Universalis 5 writes each value
// of a DNA string in, for genes.Genes.StringValueSize: two, the low byte
// first, where Victoria 3 and Crusader Kings 3 write one. Its values are
// still from 0 to 255, so the high byte is 0, but a string of one byte each
// is half as long as the game's and holds another number of genes.
const DNAStringValueSize = 2
