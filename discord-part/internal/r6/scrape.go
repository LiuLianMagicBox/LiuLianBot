package r6

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

func (c *Catalog) page(ctx context.Context, addr string) (*goquery.Document, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", addr, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s returned %s", req.URL.Path, resp.Status)
	}
	return goquery.NewDocumentFromReader(io.LimitReader(resp.Body, 16<<20))
}

func absolute(base, href string) string {
	u, err := url.Parse(base)
	if err != nil || href == "" {
		return ""
	}
	v, err := u.Parse(href)
	if err != nil {
		return ""
	}
	return v.String()
}

func firstText(s *goquery.Selection, selectors ...string) string {
	for _, selector := range selectors {
		if v := strings.TrimSpace(s.Find(selector).First().Text()); v != "" {
			return v
		}
	}
	return ""
}

func texts(s *goquery.Selection, selector string) List {
	out := List{}
	s.Find(selector).Each(func(_ int, e *goquery.Selection) {
		if t := strings.TrimSpace(e.Text()); t != "" {
			out = append(out, t)
		}
	})
	return out
}

func (c *Catalog) scrapeMaps(ctx context.Context) (Maps, error) {
	index, err := c.page(ctx, c.base+"maps")
	if err != nil {
		return nil, err
	}
	out := Maps{}
	seen := map[string]bool{}
	for _, a := range index.Find("a[href*='/game-info/maps/']").EachIter() {
		href, _ := a.Attr("href")
		addr := absolute(c.base, href)
		if addr == "" || seen[addr] || strings.HasSuffix(strings.TrimRight(addr, "/"), "/maps") {
			continue
		}
		seen[addr] = true
		doc, err := c.page(ctx, addr)
		if err != nil {
			return nil, err
		}
		m := Map{Name: firstText(doc.Selection, "[data-testid='map-name']", ".map-details__info__title", "h1", "h2"), URL: addr, Floors: List{}, Playlists: List{}}
		if m.Name == "" {
			m.Name = doc.Find("meta[property='og:title']").AttrOr("content", "")
		}
		if _, ok := out[m.Name]; ok || m.Name == "" {
			return nil, fmt.Errorf("missing or duplicate map at %s", addr)
		}
		// Ubisoft uses multiple adjacent text nodes for labels and their values.
		var segments []string
		for node := range doc.Nodes[0].Descendants() {
			if node.Type == html.TextNode && node.Parent != nil && node.Parent.Data != "script" && node.Parent.Data != "style" {
				if text := strings.TrimSpace(node.Data); text != "" {
					segments = append(segments, text)
				}
			}
		}
		plain := strings.Join(segments, "\n")
		label := func(key string) string {
			rx := regexp.MustCompile("(?i)" + key + `\s*:\s*([^\n]+)`)
			if m := rx.FindStringSubmatch(plain); len(m) > 1 {
				return strings.TrimSpace(m[1])
			}
			return ""
		}
		m.Location = label("Location")
		m.Released = label("Released")
		m.Reworked = label("Map reworked")
		for _, p := range strings.FieldsFunc(label("Playlists"), func(r rune) bool { return r == ',' || r == '/' }) {
			if p = strings.TrimSpace(p); p != "" {
				m.Playlists = append(m.Playlists, p)
			}
		}
		m.Description = firstText(doc.Selection, ".map-details__info__text")
		for _, p := range doc.Find("p").EachIter() {
			if m.Description != "" {
				break
			}
			if s := strings.TrimSpace(p.Text()); len(s) > 80 {
				m.Description = s
				break
			}
		}
		m.Blueprint = absolute(addr, doc.Find("a[href*='blueprints']").First().AttrOr("href", ""))
		for _, p := range doc.Find("h2,h3,strong").EachIter() {
			if strings.Contains(strings.ToLower(p.Text()), "blueprint") {
				for _, floor := range floorName.FindAllString(p.Parent().Text(), -1) {
					if !slices.Contains(m.Floors, floor) {
						m.Floors = append(m.Floors, floor)
					}
				}
				break
			}
		}
		out[m.Name] = m
	}
	return out, nil
}

var floorName = regexp.MustCompile(`\b[A-Z0-9]{3,}\b`)

func (c *Catalog) scrapeOperators(ctx context.Context) (Operators, error) {
	doc, err := c.page(ctx, c.base+"operators")
	if err != nil {
		return nil, err
	}
	out := Operators{"Att": {}, "Def": {}}
	seen := map[string]bool{}
	cards := doc.Find("[data-testid='operator-card']")
	if cards.Length() == 0 {
		cards = doc.Find(".oplist__cards__wrapper a,.oplist__cards__wrapper article")
	}
	for _, card := range cards.EachIter() {
		name := firstText(card, "[data-testid='operator-name']", ".operator-name", "h3", "[class*='name']", "span")
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		role := firstText(card, "[data-testid='operator-role']", "[class*='role']", ".operator__header__side__detail")
		op := Operator{Name: name, Icon: card.Find(".oplist__card__icon").First().AttrOr("src", card.Find("img").First().AttrOr("src", "")), Weapon: Loadout{texts(card, "[data-testid='weapon-primary']"), texts(card, "[data-testid='weapon-secondary']"), texts(card, "[data-testid='operator-gadget']")}}
		link := card
		if !link.Is("a") {
			link = card.Find("a").First()
		}
		addr := absolute(c.base, link.AttrOr("href", ""))
		if addr != "" && (role == "" || op.Icon == "" || len(op.Weapon.Primary) == 0 || len(op.Weapon.Secondary) == 0 || len(op.Weapon.Gadget) == 0) {
			detail, e := c.page(ctx, addr)
			if e != nil {
				return nil, e
			}
			if v := firstText(detail.Selection, ".operator__intro__role", "[data-testid='operator-role']", ".operator__header__side__detail"); v != "" {
				role = v
			}
			if icon := detail.Find(".operator__header__badge img,.operator__badge img,[data-testid='operator-icon'] img").First().AttrOr("src", ""); icon != "" {
				op.Icon = icon
			}
			for _, cat := range detail.Find(".operator__loadout__category").EachIter() {
				title := strings.ToLower(firstText(cat, ".operator__loadout__category__title"))
				items := texts(cat, ".operator__loadout__weapon p:first-child")
				if len(items) == 0 {
					continue
				}
				switch {
				case strings.Contains(title, "primary"):
					op.Weapon.Primary = items
				case strings.Contains(title, "secondary"):
					op.Weapon.Secondary = items
				case strings.Contains(title, "gadget"):
					op.Weapon.Gadget = items
				}
			}
		}
		switch r := strings.ToLower(role); {
		case strings.HasPrefix(r, "attack"):
			out["Att"][name] = op
		case strings.HasPrefix(r, "defen"):
			out["Def"][name] = op
		default:
			return nil, fmt.Errorf("unknown side for %s", name)
		}
	}
	return out, nil
}
