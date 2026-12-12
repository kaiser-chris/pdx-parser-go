package genes

import (
	"encoding/base64"
	"strings"

	"github.com/kaiser-chris/pdx-parser-go/report"
)

// A DNA string is the other way the game writes a DNA, more compact than the
// genes of a portrait_info, as the dna field of a definition of
// common/dna_data has it:
//
//	z78g+0cGKAYrmni4AAAAfACIAKEAWgB3AH8AdQCAAIAAiwCLAIgAdgBnAHsAegBbAGkAjAC...
//
// It is base64 of four values for each gene, the four a gene has in a
// portrait_info, each in a byte in Victoria 3 and Crusader Kings 3 and in two
// in Europa Universalis 5, the low byte first; see Genes.StringValueSize.
// For a colour gene they are the two places in its palette of the dominant
// allele and then those of the recessive one, and for a morph or accessory
// gene the index of the template and the strength of the dominant allele and
// then those of the recessive one. The index is the one the template gives
// itself, not its place in the gene.
//
// The string names no gene. The genes follow each other in the order they
// are first read from the files of common/genes, whatever their kind, and
// the special genes are not part of it. Most files hold genes of one kind,
// so the order is that of the files: Europa Universalis 5's expressions, in
// a file of special genes whose special_genes block is commented out, come
// after all its accessory genes, and A Game of Thrones' dragon accessory
// genes come before its dragon morph genes. Taking every morph gene before
// every accessory gene put the eyes, the eyelashes and the hair in the
// places of other genes. A string is therefore only read right with the
// genes it was written with: a gene added to the game since moves every gene
// after it, and a string written before reads as nonsense from there on,
// which nothing in the string can tell.

// subjectDNAString names a DNA string in diagnostics.
const subjectDNAString = "DNA string"

// valuesPerGene is how many values a gene takes in a DNA string.
const valuesPerGene = 4

// valueSize is how many bytes each value of a DNA string takes: one, unless
// the genes say two.
func (g *Genes) valueSize() int {
	if g.StringValueSize == 2 {
		return 2
	}

	return 1
}

// stringGene is a gene in its place in a DNA string, with the templates of a
// morph or accessory gene by the index they go by in it.
type stringGene struct {
	name      string
	colour    bool
	templates map[int]string
	indices   map[string]int

	// first is the template of the lowest index, which an allele of a
	// template the gene does not have is read and written as.
	first string
}

// stringGenes returns the genes in the order a DNA string has them. Genes
// that were not read from files, which have no order of their own, follow
// in the order of their kinds.
func (g *Genes) stringGenes() []stringGene {
	order := make([]stringGene, 0, g.ColorGenes.Len()+g.MorphGenes.Len()+g.AccessoryGenes.Len())
	listed := map[string]bool{}

	colour := func(name string) {
		order = append(order, stringGene{name: name, colour: true})
		listed[name] = true
	}

	morph := func(name string, gene *MorphGene) {
		entry := newStringGene(name)
		for _, template := range gene.Templates {
			entry.add(template.Name, template.Index)
		}

		order = append(order, entry)
		listed[name] = true
	}

	accessory := func(name string, gene *AccessoryGene) {
		entry := newStringGene(name)
		for _, template := range gene.Templates {
			entry.add(template.Name, template.Index)
		}

		order = append(order, entry)
		listed[name] = true
	}

	for _, name := range g.dnaOrder {
		if listed[name] {
			continue
		}

		if g.ColorGenes.Has(name) {
			colour(name)
		} else if gene, ok := g.MorphGenes.Get(name); ok {
			morph(name, gene)
		} else if gene, ok := g.AccessoryGenes.Get(name); ok {
			accessory(name, gene)
		}
	}

	for name := range g.ColorGenes.All() {
		if !listed[name] {
			colour(name)
		}
	}

	for name, gene := range g.MorphGenes.All() {
		if !listed[name] {
			morph(name, gene)
		}
	}

	for name, gene := range g.AccessoryGenes.All() {
		if !listed[name] {
			accessory(name, gene)
		}
	}

	return order
}

func newStringGene(name string) stringGene {
	return stringGene{name: name, templates: map[int]string{}, indices: map[string]int{}}
}

// add gives the gene a template. A template of an index another already has
// is left to the first, as the game would find that one first.
func (s *stringGene) add(template string, index int) {
	if _, taken := s.templates[index]; taken {
		return
	}

	if len(s.templates) == 0 || index < s.indices[s.first] {
		s.first = template
	}

	s.templates[index] = template
	s.indices[template] = index
}

// ReadString reads a DNA string, with the genes it was written with, into the
// genes of a DNA as a portrait_info would give them, in the order of the
// string.
//
// Reading never fails. Text that is not base64 reads as a DNA of no genes;
// a string of more or fewer genes than there are, written with another list
// of genes, reads as far as both go; and an allele of a template its gene
// does not have reads as the gene's first template. Each is reported.
func (g *Genes) ReadString(text string) (*DNA, report.Diagnostics) {
	collector := &report.Collector{}
	problem := func(severity report.Severity, format string, args ...any) {
		collector.Addf(severity, "", "", 0, 0, subjectDNAString, format, args...)
	}

	dna := &DNA{String: text, Enabled: true}

	data, err := decodeBase64(text)
	if err != nil {
		problem(report.SeverityError, "it is not base64: %v; no genes read", err)

		return dna, collector.Diagnostics
	}

	order := g.stringGenes()

	// A string is read in the size of value whose genes it holds as many
	// of as there are, whichever the genes say, so that one of either game
	// reads right.
	size := g.valueSize()

	for _, other := range []int{1, 2} {
		if len(data) == len(order)*valuesPerGene*other && len(data) != len(order)*valuesPerGene*size {
			size = other
		}
	}

	bytesPerGene := valuesPerGene * size

	if len(data)%bytesPerGene != 0 {
		problem(report.SeverityWarning, "it is %d bytes long, which is not a whole number of genes of %d bytes; the last %d left out", len(data), bytesPerGene, len(data)%bytesPerGene)
	}

	count := len(data) / bytesPerGene

	if count != len(order) {
		problem(report.SeverityWarning, "it holds %d genes and there are %d: it was written with other genes, and is read as far as both go", count, len(order))
	}

	for index := range min(count, len(order)) {
		gene := order[index]

		var values [valuesPerGene]int

		for position := range values {
			at := index*bytesPerGene + position*size
			for byteIndex := range size {
				values[position] |= int(data[at+byteIndex]) << (8 * byteIndex)
			}
		}

		value := GeneValue{Gene: gene.name}

		if gene.colour {
			value.Colour = true
			value.Dominant = Allele{Value: values[0], Second: values[1]}
			value.Recessive = Allele{Value: values[2], Second: values[3]}
		} else {
			value.Dominant = Allele{Template: gene.template(values[0], problem), Value: values[1]}
			value.Recessive = Allele{Template: gene.template(values[2], problem), Value: values[3]}
		}

		dna.Genes = append(dna.Genes, value)
	}

	return dna, collector.Diagnostics
}

// decodeBase64 reads base64 with or without its padding, and with the line
// breaks or spaces a string copied from a file may have picked up.
func decodeBase64(text string) ([]byte, error) {
	text = strings.Join(strings.Fields(text), "")

	return base64.RawStdEncoding.DecodeString(strings.TrimRight(text, "="))
}

// template returns the template of an index, or the first template of a gene
// that has no template of that index. A gene of no templates at all, as
// Europa Universalis 5's pose, which a DNA gives as "" 127, reads as the
// empty template, whatever the index.
func (s *stringGene) template(index int, problem func(report.Severity, string, ...any)) string {
	if len(s.templates) == 0 {
		return ""
	}

	if template, ok := s.templates[index]; ok {
		return template
	}

	problem(report.SeverityWarning, "gene %s has no template of index %d; read as %q", s.name, index, s.first)

	return s.first
}

// WriteString writes the genes of a DNA as a DNA string, which ReadString
// reads back as the same genes with the same list of genes.
//
// Writing never fails. A gene the DNA does not give is written as zeros,
// which is the first template at no strength, and a gene the DNA gives that
// is not among the genes, such as a special gene, is left out, since the
// string has no place for it. An allele of a template its gene does not have
// is written as the gene's first template. Each is reported.
func (g *Genes) WriteString(dna *DNA) (string, report.Diagnostics) {
	collector := &report.Collector{}
	problem := func(severity report.Severity, format string, args ...any) {
		collector.Addf(severity, "", "", 0, 0, subjectDNAString, format, args...)
	}

	order := g.stringGenes()
	size := g.valueSize()
	data := make([]byte, 0, len(order)*valuesPerGene*size)

	// write adds the four values of a gene, each in its size, the low byte
	// first.
	write := func(values ...int) {
		for _, value := range values {
			value = min(max(value, 0), 1<<(8*size)-1)
			for byteIndex := range size {
				data = append(data, byte(value>>(8*byteIndex)))
			}
		}
	}

	given := map[string]*GeneValue{}

	if dna != nil {
		for index := range dna.Genes {
			given[dna.Genes[index].Gene] = &dna.Genes[index]
		}
	}

	var missing []string

	for _, gene := range order {
		value, ok := given[gene.name]
		if !ok {
			missing = append(missing, gene.name)
			write(0, 0, 0, 0)

			continue
		}

		delete(given, gene.name)

		if gene.colour {
			write(value.Dominant.Value, value.Dominant.Second, value.Recessive.Value, value.Recessive.Second)

			continue
		}

		write(gene.index(value.Dominant.Template, size, problem), value.Dominant.Value,
			gene.index(value.Recessive.Template, size, problem), value.Recessive.Value)
	}

	if len(missing) > 0 {
		problem(report.SeverityInfo, "the DNA does not give %s; written as zeros", strings.Join(missing, ", "))
	}

	if dna != nil {
		var unknown []string

		for _, value := range dna.Genes {
			if _, left := given[value.Gene]; left {
				unknown = append(unknown, value.Gene)
				delete(given, value.Gene)
			}
		}

		if len(unknown) > 0 {
			problem(report.SeverityWarning, "%s is not among the genes a DNA string holds; left out", strings.Join(unknown, ", "))
		}
	}

	return base64.StdEncoding.EncodeToString(data), collector.Diagnostics
}

// index returns the index of a template, or that of the gene's first
// template for one it does not have. A gene of no templates at all writes the
// empty template it is given as 0.
func (s *stringGene) index(template string, size int, problem func(report.Severity, string, ...any)) int {
	if len(s.indices) == 0 && template == "" {
		return 0
	}

	index, ok := s.indices[template]
	if !ok {
		problem(report.SeverityWarning, "gene %s has no template %q; written as %q", s.name, template, s.first)

		index = s.indices[s.first]
	}

	// The games number templates past what a value holds, as Crusader Kings
	// 3 does since it took the limit of an accessory gene's index from 255
	// to that of a 32-bit integer, but a DNA string writes each in a byte,
	// or two in Europa Universalis 5.
	if largest := 1<<(8*size) - 1; index > largest {
		problem(report.SeverityWarning, "gene %s: template %q has index %d, more than the %d a DNA string holds; written as %d", s.name, template, index, largest, largest)

		return largest
	}

	return max(index, 0)
}
