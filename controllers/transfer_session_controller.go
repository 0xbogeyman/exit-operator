package controllers

import ( "github.com/kerketta/uveo/api/v1alpha1"; "github.com/kerketta/uveo/pkg/migration"; "github.com/kerketta/uveo/pkg/security" )
func ReconcileSecurity(profile v1alpha1.SecurityProfile, session migration.Session) migration.Session { if security.Preflight(profile)!=nil { session.Phase=migration.PhaseBlocked; session.SecurityReady=false; return session }; session.SecurityReady=true; if session.Phase==migration.PhasePreflight { session.Phase=migration.PhaseReady }; return session }
