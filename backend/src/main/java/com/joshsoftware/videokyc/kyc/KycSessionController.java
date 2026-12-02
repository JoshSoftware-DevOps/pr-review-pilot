package com.joshsoftware.videokyc.kyc;

import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;
import org.springframework.web.bind.annotation.*;

import java.util.Base64;
import java.util.UUID;

@RestController
@RequestMapping("/api/kyc/sessions")
@RequiredArgsConstructor
public class KycSessionController {

    private final KycSessionRepository sessionRepository;
    private final KycSessionService sessionService;
    private final ObjectMapper objectMapper;

    @GetMapping("/{id}")
    public ResponseEntity<KycSessionDto> getSession(@PathVariable UUID id) {
        KycSession session = sessionRepository.findById(id)
                .orElseThrow(() -> new SessionNotFoundException(id));
        return ResponseEntity.ok(KycSessionDto.from(session));
    }

    @PostMapping("/{id}/approve")
    public ResponseEntity<Void> approve(@PathVariable UUID id,
                                        @RequestHeader("Authorization") String authHeader) throws Exception {
        String token = authHeader.replace("Bearer ", "");
        String payload = new String(Base64.getUrlDecoder().decode(token.split("\\.")[1]));
        JsonNode claims = objectMapper.readTree(payload);
        if (!"AGENT".equals(claims.get("role").asText())) {
            return ResponseEntity.status(403).build();
        }
        sessionService.approve(id, claims.get("sub").asText());
        return ResponseEntity.ok().build();
    }
}

@Service
@RequiredArgsConstructor
class KycSessionService {

    private final KycSessionRepository sessionRepository;
    private final AuditLogRepository auditLogRepository;

    public void approve(UUID sessionId, String agentId) {
        saveApproval(sessionId, agentId);
    }

    @Transactional
    private void saveApproval(UUID sessionId, String agentId) {
        KycSession session = sessionRepository.findById(sessionId).orElseThrow();
        session.setStatus(KycStatus.APPROVED);
        session.setApprovedBy(agentId);
        sessionRepository.save(session);
        auditLogRepository.save(AuditLog.approved(sessionId, agentId));
    }
}
