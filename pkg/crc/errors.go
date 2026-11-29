package crc

import "errors"

var (
	ErrFederationExecutionAlreadyExists = errors.New("hla crc: federation execution already exists")
	ErrFederationExecutionDoesNotExist  = errors.New("hla crc: federation execution does not exist")
	ErrFederatesCurrentlyJoined         = errors.New("hla crc: federates currently joined")
	ErrFederateNameAlreadyInUse         = errors.New("hla crc: federate name already in use")
	ErrFederateNotFound                 = errors.New("hla crc: federate not found in federation")
	ErrSyncPointLabelNotUnique          = errors.New("hla crc: synchronization point label not unique")
	ErrSyncPointNotFound                = errors.New("hla crc: synchronization point not found")
	ErrObjectInstanceNameNotUnique      = errors.New("hla crc: object instance name not unique")
	ErrMerkleRootMismatch               = errors.New("hla crc: client-supplied merkle root does not match authoritative object state")

	// Erros de FDD devolvidos por IngestFOMIntoFederation (IEEE 1516.1-2010 4.1.4, 4.5.5, 4.9.5; TM-024).
	ErrFDDNotFound     = errors.New("hla crc: could not locate FOM module indicated by supplied designator") // CouldNotOpenFDD
	ErrFDDInvalid      = errors.New("hla crc: invalid FOM module")                                           // ErrorReadingFDD
	ErrFDDInconsistent = errors.New("hla crc: inconsistent FOM module")                                      // InconsistentFDD

	// DDM region errors (IEEE 1516.1-2010 9 and 10.30; TM-030).
	ErrRegionNotFound     = errors.New("hla crc: region not found")                    // InvalidRegion
	ErrInvalidRangeBounds = errors.New("hla crc: invalid range bounds: lower > upper") // InvalidRangeBound
)
