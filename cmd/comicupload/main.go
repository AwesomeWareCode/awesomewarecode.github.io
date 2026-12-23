package main

import (
	"bufio"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var (
	root = flag.String("root", ".", "the site's root directory")
	in   = bufio.NewReader(os.Stdin)
)

type comic struct {
	number int
	image  string
	custom bool
	wide   bool
	date   string
}

func usage() {
	fmt.Fprintf(flag.CommandLine.Output(), `usage: comicupload [-root dir] list|add|remove|redate

Lists, adds, removes and redates Funny Bites comics in comics.db.
redate takes several comics at once (e.g. 100-111 or 100,103,105-107), but then only changes their time of day.
Dates are typed and shown in this machine's time zone, and stored in the server's.

`)
	flag.PrintDefaults()
}

func main() {
	flag.Usage = usage
	flag.Parse()
	if flag.NArg() != 1 {
		usage()
		os.Exit(2)
	}

	db, err := sql.Open("sqlite3", filepath.Join(*root, "comics.db"))
	if err != nil {
		fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`
	create table if not exists comics (
		number integer not null primary key,
		image text not null,
		custom integer not null default 0,
		wide integer not null default 0,
		date text not null
	);`); err != nil {
		fatal(err)
	}

	switch flag.Arg(0) {
	case "list":
		err = list(db)
	case "add":
		err = add(db)
	case "remove":
		err = remove(db)
	case "redate":
		err = redate(db)
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	if errors.Is(err, io.EOF) {
		fmt.Fprintln(os.Stderr, "\ncancelled")
	} else {
		fmt.Fprintln(os.Stderr, "comicupload:", err)
	}
	os.Exit(1)
}

func list(db *sql.DB) error {
	rows, err := db.Query("select number, image, custom, wide, date from comics order by number")
	if err != nil {
		return err
	}
	defer rows.Close()

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "#\tDATE\tSTATUS\tFLAGS\tIMAGE")
	for rows.Next() {
		var c comic
		if err := rows.Scan(&c.number, &c.image, &c.custom, &c.wide, &c.date); err != nil {
			return err
		}
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\n", c.number, labelledLocalDate(c.date), status(c), flags(c), c.image)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return tw.Flush()
}

func status(c comic) string {
	date, err := time.ParseInLocation("2006-01-02 15:04", c.date, time.UTC)
	switch {
	case err != nil:
		return "bad date"
	case !exists(assetFile(*root, c.image)):
		return "missing image"
	case date.After(time.Now()):
		return "scheduled"
	}
	return "posted"
}

func flags(c comic) string {
	var f []string
	if c.custom {
		f = append(f, "custom")
	}
	if c.wide {
		f = append(f, "wide")
	}
	if len(f) == 0 {
		return "-"
	}
	return strings.Join(f, ",")
}

func add(db *sql.DB) error {
	var next int
	if err := db.QueryRow("select coalesce(max(number), 0) + 1 from comics").Scan(&next); err != nil {
		return err
	}

	var c comic
	for {
		c.number = askInt("Number", next)
		old, err := get(db, c.number)
		if err != nil {
			return err
		}
		if old == nil {
			break
		}
		fmt.Printf("%d is already in the database (%s, %s).\n", old.number, old.image, labelledLocalDate(old.date))
		if askBool("Replace it?", false) {
			break
		}
	}

	for {
		def := fmt.Sprintf("/assets/bites/%d.png", c.number)
		if !exists(assetFile(*root, def)) {
			def = ""
		}
		c.image = toSitePath(ask("Image", def))
		if exists(assetFile(*root, c.image)) {
			break
		}
		fmt.Printf("%s doesn't exist; add it to the repo first.\n", assetFile(*root, c.image))
	}

	c.custom = askBool("Custom page?", false)
	if c.custom {
		page := filepath.Join(*root, "pages", "funnybites", fmt.Sprintf("%d.md", c.number))
		dir := filepath.Join(*root, "pages", "funnybites", strconv.Itoa(c.number), "index.md")
		if !exists(page) && !exists(dir) {
			fmt.Printf("Note: %s doesn't exist yet; its page will show an error until it does.\n", page)
		}
	} else {
		c.wide = askBool("Wide shot?", false)
	}

	c.date = askDate("now")
	printServerTime(c.date)

	thumb := fmt.Sprintf("/assets/bites/thumbnail_%d.png", c.number)
	if !exists(assetFile(*root, thumb)) {
		fmt.Printf("Note: no %s, so the index will use the full image.\n", thumb)
	}

	printComic(c)
	if !askBool("Add it?", true) {
		fmt.Println("Nothing changed.")
		return nil
	}

	_, err := db.Exec("insert or replace into comics (number, image, custom, wide, date) values (?, ?, ?, ?, ?)",
		c.number, c.image, c.custom, c.wide, c.date)
	if err != nil {
		return err
	}
	fmt.Printf("Added %d.\n", c.number)
	return nil
}

func remove(db *sql.DB) error {
	var last int
	if err := db.QueryRow("select coalesce(max(number), 0) from comics").Scan(&last); err != nil {
		return err
	}

	n := askInt("Number", last)
	c, err := get(db, n)
	if err != nil {
		return err
	}
	if c == nil {
		return fmt.Errorf("%d isn't in the database", n)
	}

	printComic(*c)
	if !askBool("Remove it? Its files stay in the repo.", false) {
		fmt.Println("Nothing changed.")
		return nil
	}
	if _, err := db.Exec("delete from comics where number = ?", n); err != nil {
		return err
	}
	fmt.Printf("Removed %d.\n", n)
	return nil
}

func redate(db *sql.DB) error {
	var last int
	if err := db.QueryRow("select coalesce(max(number), 0) from comics").Scan(&last); err != nil {
		return err
	}

	numbers := askNumbers("Number(s)", last)
	if len(numbers) > 1 {
		return changeTimeOfDay(db, numbers)
	}

	n := numbers[0]
	c, err := get(db, n)
	if err != nil {
		return err
	}
	if c == nil {
		return fmt.Errorf("%d isn't in the database", n)
	}
	printComic(*c)

	date := askDate(storedToLocalDate(c.date))
	if date == c.date {
		fmt.Println("Nothing changed.")
		return nil
	}
	printServerTime(date)
	if !askBool(fmt.Sprintf("Change %d from %s to %s?", n, labelledLocalDate(c.date), labelledLocalDate(date)), true) {
		fmt.Println("Nothing changed.")
		return nil
	}
	if _, err := db.Exec("update comics set date = ? where number = ?", date, n); err != nil {
		return err
	}
	fmt.Printf("Redated %d (%s).\n", n, status(comic{number: n, image: c.image, date: date}))

	if c.custom {
		warnToEditPostedLine(n, date)
	}
	return nil
}

func warnToEditPostedLine(n int, date string) {
	page := filepath.Join(*root, "pages", "funnybites", fmt.Sprintf("%d.md", n))
	if !exists(page) {
		page = filepath.Join(*root, "pages", "funnybites", strconv.Itoa(n), "index.md")
	}
	fmt.Fprintf(os.Stderr, "Warning: %d has a custom page with its date written into it; change its Posted line in %s to \"Posted %s\" yourself.\n",
		n, page, postedLabel(date))
}

func postedLabel(date string) string {
	d, _ := time.ParseInLocation("2006-01-02 15:04", date, time.UTC)
	return uploadedLabel(d)
}

func changeTimeOfDay(db *sql.DB, numbers []int) error {
	var comics []comic
	for _, n := range numbers {
		c, err := get(db, n)
		if err != nil {
			return err
		}
		if c == nil {
			fmt.Printf("%d isn't in the database, skipping it.\n", n)
			continue
		}
		comics = append(comics, *c)
	}
	if len(comics) == 0 {
		return errors.New("none of those are in the database")
	}
	custom := map[int]bool{}
	for _, c := range comics {
		custom[c.number] = c.custom
	}

	def := storedToLocalDate(comics[0].date)[len("2006-01-02 "):]
	for _, c := range comics {
		if storedToLocalDate(c.date)[len("2006-01-02 "):] != def {
			def = ""
		}
	}
	var clock string
	for {
		clock = ask(fmt.Sprintf("Post time for all of them, your time (HH:MM %s)", time.Now().Format("MST")), def)
		if _, err := time.Parse("15:04", clock); err == nil {
			break
		}
		fmt.Println("That isn't a time in the form 21:30.")
	}

	type change struct {
		number   int
		from, to string
	}
	var changes []change
	fmt.Println()
	for _, c := range comics {
		to := localToStoredDate(storedToLocalDate(c.date)[:len("2006-01-02")] + " " + clock)
		if to == c.date {
			continue
		}
		changes = append(changes, change{c.number, c.date, to})
		fmt.Printf("  %d: %s -> %s\n", c.number, labelledLocalDate(c.date), labelledLocalDate(to))
	}
	if len(changes) == 0 {
		fmt.Println("Nothing changed.")
		return nil
	}
	fmt.Println()
	var dates []string
	for _, c := range changes {
		dates = append(dates, c.to)
	}
	printServerTime(dates...)
	if !askBool(fmt.Sprintf("Change these %d?", len(changes)), true) {
		fmt.Println("Nothing changed.")
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, c := range changes {
		if _, err := tx.Exec("update comics set date = ? where number = ?", c.to, c.number); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	fmt.Printf("Redated %d comics.\n", len(changes))

	for _, c := range changes {
		if custom[c.number] && postedLabel(c.from) != postedLabel(c.to) {
			warnToEditPostedLine(c.number, c.to)
		}
	}
	return nil
}

func printServerTime(dates ...string) {
	for _, date := range dates {
		fmt.Fprintf(os.Stderr, "Note: %s your time is %s %s on the server.\n", labelledLocalDate(date), date, time.UTC)
	}
}

func storedToLocalDate(date string) string {
	d, err := time.ParseInLocation("2006-01-02 15:04", date, time.UTC)
	if err != nil {
		return date
	}
	return d.In(time.Local).Format("2006-01-02 15:04")
}

func labelledLocalDate(date string) string {
	d, err := time.ParseInLocation("2006-01-02 15:04", date, time.UTC)
	if err != nil {
		return date
	}
	return d.In(time.Local).Format("2006-01-02 15:04 MST")
}

func localToStoredDate(date string) string {
	d, _ := time.ParseInLocation("2006-01-02 15:04", date, time.Local)
	return d.In(time.UTC).Format("2006-01-02 15:04")
}

func printComic(c comic) {
	fmt.Printf("\n  number: %d\n  image:  %s\n  flags:  %s\n  date:   %s (%s)\n\n", c.number, c.image, flags(c), labelledLocalDate(c.date), status(c))
}

func get(db *sql.DB, n int) (*comic, error) {
	var c comic
	err := db.QueryRow("select number, image, custom, wide, date from comics where number = ?", n).
		Scan(&c.number, &c.image, &c.custom, &c.wide, &c.date)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func toSitePath(s string) string {
	s = filepath.ToSlash(s)
	switch {
	case strings.HasPrefix(s, "/assets/"):
		return s
	case strings.HasPrefix(s, "assets/"), strings.HasPrefix(s, "./assets/"):
		return "/" + strings.TrimPrefix(s, "./")
	case !strings.Contains(s, "/"):
		return "/assets/bites/" + s
	}
	return s
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func ask(prompt, def string) string {
	for {
		if def != "" {
			fmt.Printf("%s [%s]: ", prompt, def)
		} else {
			fmt.Printf("%s: ", prompt)
		}
		line := readLine()
		if line != "" {
			return line
		}
		if def != "" {
			return def
		}
	}
}

func readLine() string {
	line, err := in.ReadString('\n')
	line = strings.TrimSpace(line)
	if err != nil && line == "" {
		fatal(err)
	}
	return line
}

func askDate(def string) string {
	for {
		answer := ask(fmt.Sprintf("Post date, your time (YYYY-MM-DD HH:MM %s, or now)", time.Now().Format("MST")), def)
		if answer == "now" {
			return time.Now().In(time.UTC).Format("2006-01-02 15:04")
		}
		if _, err := time.ParseInLocation("2006-01-02 15:04", answer, time.Local); err == nil {
			return localToStoredDate(answer)
		}
		fmt.Println("That isn't a date in the form 2026-10-17 21:30.")
	}
}

func askNumbers(prompt string, def int) []int {
	for {
		numbers, err := parseNumbers(ask(prompt, strconv.Itoa(def)))
		if err == nil {
			return numbers
		}
		fmt.Println(err)
	}
}

func parseNumbers(s string) ([]int, error) {
	var numbers []int
	seen := map[int]bool{}
	for _, part := range strings.Split(s, ",") {
		lo, hi, isRange := strings.Cut(strings.TrimSpace(part), "-")
		from, err := strconv.Atoi(strings.TrimSpace(lo))
		to := from
		if err == nil && isRange {
			to, err = strconv.Atoi(strings.TrimSpace(hi))
		}
		if err != nil || from < 1 || to < from {
			return nil, fmt.Errorf("%q isn't a comic number or range like 100-111.", strings.TrimSpace(part))
		}
		for n := from; n <= to; n++ {
			if !seen[n] {
				seen[n] = true
				numbers = append(numbers, n)
			}
		}
	}
	return numbers, nil
}

func askInt(prompt string, def int) int {
	for {
		n, err := strconv.Atoi(ask(prompt, strconv.Itoa(def)))
		if err == nil && n > 0 {
			return n
		}
		fmt.Println("That isn't a comic number.")
	}
}

func askBool(prompt string, def bool) bool {
	hint := "y/N"
	if def {
		hint = "Y/n"
	}
	for {
		fmt.Printf("%s (%s): ", prompt, hint)
		switch strings.ToLower(readLine()) {
		case "":
			return def
		case "y", "yes":
			return true
		case "n", "no":
			return false
		}
	}
}
