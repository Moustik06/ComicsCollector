## Comics Collector
### Un bot Discord pour automatiser la collecte, le traitement et le reporting de nouvelles soumissions de comics à partir d'une communauté.

### Architecture

Le projet suit les principes de la Clean Architecture :

Discord Event -> [Handler] -> [Service] -> [Repository] -> Database

### Stack Technique
- Go
- GORM avec SQLite
- discordgo
- Architecture Hexagonale (Clean Architecture)